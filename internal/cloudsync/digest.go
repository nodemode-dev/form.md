package cloudsync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"math"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/nodemode-ai/form.md/internal/crypt"
	"github.com/nodemode-ai/form.md/internal/store"
)

var skipTables = map[string]bool{
	"instance": true, "sessions": true, "page_views": true, "page_visits": true, "audit_log": true, "ai_usage": true,
	"mcp_idempotency": true, "event_cursors": true, "automations_next": true, "oauth_codes": true, "oauth_requests": true,
	"webhook_deliveries": true, "schema_migrations": true,
}

var skipColumns = map[string]bool{
	"last_seen_at": true, "last_used_at": true, "last_used_ip": true, "used_at": true, "last_run_at": true,
	"last_status": true, "last_error": true, "last_at": true, "last_id": true,
}

func skipTable(name string) bool {
	return skipTables[name] || strings.HasPrefix(name, "search_") || strings.HasPrefix(name, "sqlite_")
}

func openRead(dataDir string, key *crypt.Key) (*sql.DB, error) {
	q := url.Values{}
	q.Set("mode", "ro")
	if key != nil {
		if err := store.Register(key); err != nil {
			return nil, err
		}
		q.Set("vfs", store.VFSName)
		q.Add("_pragma", "temp_store(MEMORY)")
	}
	q.Add("_pragma", "busy_timeout(10000)")
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dataDir, store.FileName)+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func digest(ctx context.Context, q queryer, dataDir string) (string, error) {
	rows, err := q.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name")
	if err != nil {
		return "", err
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return "", err
		}
		if !skipTable(n) {
			tables = append(tables, n)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	total := sha256.New()
	for _, t := range tables {
		cols, err := columns(ctx, q, t)
		if err != nil {
			return "", err
		}
		if len(cols) == 0 {
			continue
		}
		sums, err := rowSums(ctx, q, t, cols)
		if err != nil {
			if strings.Contains(err.Error(), "no such module") {
				continue
			}
			return "", err
		}
		total.Write([]byte(t + "\x00" + strings.Join(cols, "\x1f") + "\x00"))
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(sums)))
		total.Write(n[:])
		for _, s := range sums {
			total.Write(s[:])
		}
	}
	if err := filesDigest(total, dataDir); err != nil {
		return "", err
	}
	return hex.EncodeToString(total.Sum(nil)), nil
}

func columns(ctx context.Context, q queryer, table string) ([]string, error) {
	rows, err := q.QueryContext(ctx, "SELECT name FROM pragma_table_info(?) ORDER BY cid", table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		if !skipColumns[n] {
			cols = append(cols, n)
		}
	}
	return cols, rows.Err()
}

func rowSums(ctx context.Context, q queryer, table string, cols []string) ([][32]byte, error) {
	quoted := make([]string, len(cols))
	for i, c := range cols {
		quoted[i] = quoteIdent(c)
	}
	rows, err := q.QueryContext(ctx, "SELECT "+strings.Join(quoted, ", ")+" FROM "+quoteIdent(table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	var sums [][32]byte
	var buf bytes.Buffer
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		buf.Reset()
		for _, v := range vals {
			writeValue(&buf, v)
		}
		sums = append(sums, sha256.Sum256(buf.Bytes()))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(sums, func(i, j int) bool { return bytes.Compare(sums[i][:], sums[j][:]) < 0 })
	return sums, nil
}

func writeValue(b *bytes.Buffer, v any) {
	var n [8]byte
	switch x := v.(type) {
	case nil:
		b.WriteByte(0)
	case int64:
		b.WriteByte(1)
		binary.BigEndian.PutUint64(n[:], uint64(x))
		b.Write(n[:])
	case float64:
		b.WriteByte(2)
		binary.BigEndian.PutUint64(n[:], math.Float64bits(x))
		b.Write(n[:])
	case string:
		b.WriteByte(3)
		binary.BigEndian.PutUint64(n[:], uint64(len(x)))
		b.Write(n[:])
		b.WriteString(x)
	case []byte:
		b.WriteByte(4)
		binary.BigEndian.PutUint64(n[:], uint64(len(x)))
		b.Write(n[:])
		b.Write(x)
	case bool:
		b.WriteByte(5)
		if x {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
	default:
		b.WriteByte(6)
	}
}

type hasher interface{ Write([]byte) (int, error) }

func filesDigest(h hasher, dataDir string) error {
	root := filepath.Join(dataDir, "files")
	var lines []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		lines = append(lines, filepath.ToSlash(rel)+"\x00"+strconv.FormatInt(info.Size(), 10))
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	sort.Strings(lines)
	for _, l := range lines {
		h.Write([]byte(l + "\n"))
	}
	return nil
}
