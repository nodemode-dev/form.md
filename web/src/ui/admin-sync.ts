import { ApiError } from "../engine/api";
import type { CloudSyncMark, CloudSyncStatus, Engine } from "../engine";
import { formatDateTime, formatRelative } from "../engine/format";
import { t } from "../engine/i18n";
import { confirmDialog, type Tab } from "./dialog";
import { h, setText } from "./dom";
import { busy, button, choices, field, input, section, status } from "./form";
import { iconNode } from "./icons";
import { reconcile } from "./list";

type Device = CloudSyncStatus["devices"][number];

const REFRESH_MS = 30000;

function when(ms: number | undefined): string {
  return ms ? formatDateTime(ms) : t("Never");
}

function row(title: string, value: HTMLElement): HTMLElement {
  return h("div", { class: "row" }, h("div", { class: "row__main" }, h("span", { class: "row__title", text: title }), value), h("span"));
}

export function cloudSyncTab(engine: Engine): Tab {
  return {
    id: "sync",
    label: t("Cloud sync"),
    icon: "cloud",
    visible: () => engine.state.get("me")?.user.role === "owner",
    render(panel) {
      const st = status();
      let data: CloudSyncStatus | null = null;
      let place: ReturnType<typeof choices<string>> | null = null;

      const intro = section(
        t("Cloud sync"),
        t("Keep this workspace the same on your computers through a folder that Google Drive or iCloud Drive already syncs. form.md writes encrypted snapshots there; no account is needed and nothing else leaves your computers."),
      );
      const warn = h("p", { class: "form-status", attrs: { role: "alert" } });
      warn.hidden = true;
      intro.append(warn);

      const placeSlot = h("div");
      const other = input({ name: "sync-folder", placeholder: "/path/to/a/synced/folder", autocomplete: "off" });
      const otherField = field(t("Folder"), other, t("A folder of its own inside the synced drive. It is made if it does not exist."));
      otherField.hidden = true;
      const pass = input({ type: "password", name: "sync-passphrase", autocomplete: "new-password" });
      const pass2 = input({ type: "password", name: "sync-passphrase-2", autocomplete: "new-password" });
      const deviceName = input({ name: "sync-device", placeholder: t("This computer's name"), maxlength: 80 });
      const turnOn = button(t("Turn on cloud sync"), "primary", "cloud");
      const setup = section(t("Set up"), t("Use the same folder and passphrase on every computer. The passphrase encrypts the snapshots and is never stored in the folder."));
      setup.append(
        placeSlot,
        otherField,
        field(t("Passphrase"), pass, t("At least 8 characters. Without it the snapshots cannot be read, and it cannot be recovered.")),
        field(t("Passphrase again"), pass2),
        field(t("Device name"), deviceName, t("Shown to your other computers.")),
        h("div", { class: "form-actions form-actions--start" }, turnOn),
      );
      setup.hidden = true;

      const chooseText = h("p", { class: "section__lead" });
      const useCloud = button(t("Use the workspace in the folder"), "primary", "download");
      const useThis = button(t("Replace it with this computer's workspace"), "danger", "upload");
      const choose = section(t("This folder already holds a workspace"));
      choose.append(chooseText, h("div", { class: "form-actions form-actions--start" }, useCloud, useThis));
      choose.hidden = true;

      const stateText = h("span", { class: "row__meta" });
      const folderText = h("span", { class: "row__meta" });
      const deviceText = h("span", { class: "row__meta" });
      const pushText = h("span", { class: "row__meta" });
      const pullText = h("span", { class: "row__meta" });
      const devices = h("div", { class: "rows" });
      const notice = h("p", { class: "section__lead" });
      const conflictText = h("p", { class: "section__lead" });
      const keepThis = button(t("Keep this computer's copy"), "primary", "upload");
      const keepCloud = button(t("Keep the other copy"), "default", "download");
      const conflictActions = h("div", { class: "form-actions form-actions--start" }, keepThis, keepCloud);
      const conflict = h("div", {}, conflictText, conflictActions);
      const now = button(t("Sync now"), "default", "refresh");
      const off = button(t("Turn off"), "ghost", "close");
      const live = section(t("Status"));
      live.append(
        h("div", { class: "rows" }, row(t("State"), stateText), row(t("Folder"), folderText), row(t("This device"), deviceText), row(t("Last sent"), pushText), row(t("Last received"), pullText)),
        notice,
        conflict,
        h("h4", { class: "section__title", text: t("Devices") }),
        devices,
        h("div", { class: "form-actions form-actions--start" }, now, off),
      );
      live.hidden = true;

      const stateLabel = (s: CloudSyncStatus): string => {
        switch (s.state) {
          case "synced":
            return t("Up to date");
          case "conflict":
            return t("Changed here and on another computer");
          case "newer":
            return t("A newer copy is waiting");
          case "restart":
            return t("Ready to switch at the next start");
          case "waiting":
            return t("Waiting for the drive to finish syncing");
          case "error":
            return t("Not syncing");
          default:
            return t("Off");
        }
      };

      const buildPlaces = (s: CloudSyncStatus) => {
        if (place) return;
        const opts: [string, string][] = s.providers.map((p) => [p.folder, `${p.name} (${p.folder})`]);
        opts.push(["", t("Another folder")]);
        const first = opts[0]?.[0] ?? "";
        place = choices<string>("sync-place", opts, first);
        place.el.addEventListener("change", () => {
          otherField.hidden = place?.value() !== "";
        });
        otherField.hidden = first !== "";
        placeSlot.append(field(t("Where to sync"), place.el, s.providers.length ? undefined : t("Google Drive and iCloud Drive were not found on this computer. Choose a folder that another sync app keeps up to date.")));
      };

      const paint = (s: CloudSyncStatus) => {
        data = s;
        warn.hidden = !s.data_in_cloud;
        setText(warn, s.data_in_cloud ? t("The data folder is inside {folder}. A database there can be damaged when the drive copies it half-written: move the data folder to a local disk and use cloud sync instead.", { folder: s.data_in_cloud }) : "");
        buildPlaces(s);
        setup.hidden = s.enabled || !choose.hidden;
        live.hidden = !s.enabled;
        if (!s.enabled) return;
        choose.hidden = true;
        setText(stateText, stateLabel(s) + (s.last_error ? `: ${s.last_error}` : ""));
        setText(folderText, s.folder ?? "");
        setText(deviceText, s.device_name ?? "");
        setText(pushText, when(s.last_push ? s.last_push * 1000 : 0));
        setText(pullText, when(s.last_pull ? s.last_pull * 1000 : 0));
        const restartNote = "__TAURI_INTERNALS__" in window ? t("Quit and reopen form.md to switch to it.") : t("Restart the server to switch to it.");
        setText(
          notice,
          s.state === "restart" || s.state === "newer"
            ? t("{name} saved a newer copy {when}.", { name: (s.newer ?? s.conflict)?.name ?? "", when: formatRelative((s.newer ?? s.conflict)?.at ?? Date.now()) }) + " " + restartNote + (s.kept ? " " + t("This computer's previous copy is kept at {path}.", { path: s.kept }) : "")
            : s.kept
              ? t("This computer's previous copy is kept at {path}.", { path: s.kept })
              : "",
        );
        notice.hidden = notice.textContent === "";
        conflict.hidden = s.state !== "conflict";
        if (s.conflict) setText(conflictText, t("This computer and {name} both changed the workspace since they last matched. Keep one copy; the other stays in a folder on its computer.", { name: s.conflict.name }));
        reconcile<Device, HTMLElement>(
          devices,
          s.devices,
          (d) => d.name + (d.this ? "|this" : ""),
          () => h("div", { class: "row" }, iconNode("monitor"), h("div", { class: "row__main" }, h("span", { class: "row__title" }), h("span", { class: "row__meta" })), h("span")),
          (el, d) => {
            const main = el.children[1] as HTMLElement;
            setText(main.children[0] as HTMLElement, d.this ? t("{name} (this computer)", { name: d.name }) : d.name);
            setText(main.children[1] as HTMLElement, (d.latest ? t("Newest copy") + ", " : "") + t("saved {when}", { when: formatRelative(d.at) }));
          },
        );
      };

      const load = () => engine.api.admin.cloudSync().then(paint, (err) => st.error(err));

      const folderValue = () => (place && place.value() !== "" ? place.value() : other.value.trim());

      const enable = (choice?: "this" | "cloud") =>
        engine.api.admin.cloudSyncOn({ folder: folderValue(), passphrase: pass.value, device_name: deviceName.value.trim(), ...(choice ? { choice } : {}) }).then(
          (s) => {
            pass.value = "";
            pass2.value = "";
            choose.hidden = true;
            st.say(s.state === "restart" ? t("Cloud sync is on. The workspace in the folder is used from the next start.") : t("Cloud sync is on."), "success");
            paint(s);
          },
          (err) => {
            if (err instanceof ApiError && err.code === "sync_choose") {
              const mark = err.data.cloud as CloudSyncMark | undefined;
              setText(chooseText, mark ? t("It was last saved by {name} {when}. Use it on this computer, or replace it with the workspace on this computer.", { name: mark.name, when: formatRelative(mark.at) }) : t("Use it on this computer, or replace it with the workspace on this computer."));
              choose.hidden = false;
              setup.hidden = true;
              st.clear();
              return;
            }
            st.error(err);
          },
        );

      turnOn.addEventListener("click", () => {
        if (!folderValue()) return st.say(t("Choose a folder."), "error");
        if (pass.value.length < 8) return st.say(t("Use a passphrase of at least 8 characters."), "error");
        if (pass.value !== pass2.value) return st.say(t("The passphrases do not match."), "error");
        st.clear();
        void busy(turnOn, () => enable()).catch(() => undefined);
      });
      useCloud.addEventListener("click", () => void busy(useCloud, () => enable("cloud")).catch(() => undefined));
      useThis.addEventListener("click", () => {
        void confirmDialog({
          title: t("Replace the workspace in the folder?"),
          body: t("Your other computers switch to this computer's workspace at their next start. Each keeps its own copy in a folder on that computer."),
          confirm: t("Replace it"),
          variant: "danger",
        }).then((ok) => {
          if (ok) void busy(useThis, () => enable("this")).catch(() => undefined);
        });
      });
      now.addEventListener("click", () => void busy(now, () => engine.api.admin.cloudSyncNow().then(paint, (err) => st.error(err))).catch(() => undefined));
      keepThis.addEventListener("click", () => {
        void confirmDialog({
          title: t("Keep this computer's copy?"),
          body: t("The other computer switches to this copy at its next start. Its own copy stays in a folder on that computer."),
          confirm: t("Keep this copy"),
        }).then((ok) => {
          if (ok) void busy(keepThis, () => engine.api.admin.cloudSyncResolve("this").then(paint, (err) => st.error(err))).catch(() => undefined);
        });
      });
      keepCloud.addEventListener("click", () => {
        void confirmDialog({
          title: t("Keep the other copy?"),
          body: t("This computer switches to the other copy at its next start. Its own copy stays in a folder on this computer."),
          confirm: t("Keep the other copy"),
        }).then((ok) => {
          if (ok) void busy(keepCloud, () => engine.api.admin.cloudSyncResolve("cloud").then(paint, (err) => st.error(err))).catch(() => undefined);
        });
      });
      off.addEventListener("click", () => {
        void confirmDialog({
          title: t("Turn off cloud sync?"),
          body: t("This computer stops sending and receiving. The folder and the other computers are left as they are."),
          confirm: t("Turn off"),
        }).then((ok) => {
          if (ok)
            void busy(off, () =>
              engine.api.admin.cloudSyncOff().then((s) => {
                st.clear();
                paint(s);
              }, (err) => st.error(err)),
            ).catch(() => undefined);
        });
      });

      panel.append(intro, setup, choose, live, st.el);
      void load();
      const timer = window.setInterval(() => {
        if (!panel.isConnected) return window.clearInterval(timer);
        if (data?.enabled && !panel.hidden) void load();
      }, REFRESH_MS);
      return () => void load();
    },
  };
}
