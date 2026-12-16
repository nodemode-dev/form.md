package ai.nodemode.formmd

import android.content.Context
import android.net.ConnectivityManager
import android.os.Handler
import android.os.Looper
import java.io.File
import java.io.OutputStream
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class Engine(private val context: Context) {
    data class Address(val origin: String, val key: String)

    private val program = File(context.applicationInfo.nativeLibraryDir, "libformmd_server.so")
    private val formslot = File(context.applicationInfo.nativeLibraryDir, "libformslot.so")
    val data: File = File(context.filesDir, "form.md").apply { mkdirs() }
    private val worker = Executors.newSingleThreadExecutor { task -> Thread(task, "formmd-engine").apply { isDaemon = true } }
    private val main = Handler(Looper.getMainLooper())
    private val waiting = mutableListOf<(Result<Address>) -> Unit>()
    private var outcome: Result<Address>? = null
    private var starting = false
    private var process: Process? = null
    private var pipe: OutputStream? = null
    var entered = false
    var onStopped: (() -> Unit)? = null

    private fun dns(): String = runCatching {
        val manager = context.getSystemService(ConnectivityManager::class.java)
        manager.getLinkProperties(manager.activeNetwork)?.dnsServers?.mapNotNull { it.hostAddress }?.joinToString(",").orEmpty()
    }.getOrDefault("")

    private fun launch(): Address {
        if (!program.canExecute()) throw IllegalStateException("its server program is missing from this build")
        val raw = DataKey.unwrapped(context, data)
        val secret = DataKey.line(raw)
        raw.fill(0)
        val builder = ProcessBuilder(program.absolutePath, "serve")
        builder.environment().apply {
            put("FORMMD_DESKTOP", "1")
            put("FORMMD_KEY_PIPE", "1")
            put("FORMMD_DATA", data.absolutePath)
            put("FORMMD_ADDR", "127.0.0.1:0")
            put("FORMMD_TERMINAL", "off")
            put("FORMMD_UPDATE_CHECK", "false")
            put("FORMMD_DNS", dns())
            put("HOME", context.filesDir.absolutePath)
            put("TMPDIR", context.cacheDir.absolutePath)
            if (formslot.canExecute()) put("FORMMD_FORMSLOT_BIN", formslot.absolutePath)
        }
        builder.directory(context.filesDir)
        builder.redirectErrorStream(true)
        val started = try {
            builder.start()
        } catch (e: Exception) {
            secret.fill(0)
            throw e
        }
        process = started
        pipe = started.outputStream
        try {
            started.outputStream.write(secret)
            started.outputStream.flush()
        } catch (e: java.io.IOException) {
            started.destroy()
            throw IllegalStateException("its server closed before it took its data key")
        } finally {
            secret.fill(0)
        }
        val lines = started.inputStream.bufferedReader()
        var key = ""
        var origin = ""
        val tail = ArrayDeque<String>()
        val reader = Executors.newSingleThreadExecutor()
        val found = reader.submit<Unit> {
            while (origin.isEmpty()) {
                val line = lines.readLine() ?: break
                val text = line.trim()
                when {
                    text.startsWith(KEY_LINE) -> key = text.removePrefix(KEY_LINE).trim()
                    text.startsWith(READY) -> origin = "http://127.0.0.1:" + text.removePrefix(READY).trim().trimEnd('/')
                    else -> {
                        tail.addLast(text)
                        if (tail.size > 6) tail.removeFirst()
                    }
                }
            }
        }
        runCatching { found.get(90, TimeUnit.SECONDS) }
        reader.shutdownNow()
        if (origin.isEmpty() || key.length < 32) {
            started.destroy()
            val said = tail.lastOrNull { it.isNotEmpty() } ?: "it gave no address"
            throw IllegalStateException(said)
        }
        if (!started.isAlive) throw IllegalStateException("its server stopped as it started")
        EngineProvider.publish(origin, key, "/mcp")
        worker.execute {
            runCatching { while (lines.readLine() != null) Unit }
            runCatching { started.waitFor() }
            EngineProvider.clear()
            main.post {
                if (process === started) {
                    process = null
                    outcome = null
                    entered = false
                    onStopped?.invoke()
                }
            }
        }
        return Address(origin, key)
    }

    fun whenReady(done: (Result<Address>) -> Unit) {
        outcome?.let { done(it); return }
        waiting.add(done)
        if (starting) return
        starting = true
        Thread({
            val launched = runCatching { launch() }
            val ran = process
            launched.onFailure { EngineProvider.clear() }
            main.post {
                val result = if (launched.isSuccess && (process !== ran || ran?.isAlive != true)) {
                    Result.failure(IllegalStateException("its server stopped as it started"))
                } else launched
                outcome = result.takeIf { it.isSuccess }
                starting = false
                val calls = waiting.toList()
                waiting.clear()
                calls.forEach { it(result) }
            }
        }, "formmd-start").apply { isDaemon = true }.start()
    }

    companion object {
        private const val KEY_LINE = "form-md-window-key:"
        private const val READY = "form-md desktop ready http://127.0.0.1:"
    }
}
