package ai.nodemode.formmd

import android.app.Application

class FormmdApp : Application() {
    val engine: Engine by lazy { Engine(this) }
}
