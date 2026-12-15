package land.tern.bench.rntodo

import android.os.Bundle
import com.facebook.react.ReactActivity
import com.facebook.react.ReactActivityDelegate
import com.facebook.react.defaults.DefaultReactActivityDelegate
import land.tern.bench.BenchProbe

class MainActivity : ReactActivity() {

  /**
   * Returns the name of the main component registered from JavaScript. This is used to schedule
   * rendering of the component.
   */
  override fun getMainComponentName(): String = "RNTodo"

  /** The launch arguments: the "args" extra, split at spaces, as Tern Native's host reads them. */
  private val args: List<String>
    get() = intent?.getStringExtra("args")?.trim()?.split(Regex("\\s+"))?.filter { it.isNotEmpty() } ?: emptyList()

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    BenchProbe.install(this, args)
  }

  /**
   * Returns the instance of the [ReactActivityDelegate]. Its launch options are the root
   * component's props: -todos N, -rows N, -tab todos|rows|form, -remote URL, as for
   * examples/native-todo.
   */
  override fun createReactActivityDelegate(): ReactActivityDelegate =
      object : DefaultReactActivityDelegate(this, mainComponentName) {
        override fun getLaunchOptions(): Bundle? = BenchProps.fromArguments(args)
      }
}
