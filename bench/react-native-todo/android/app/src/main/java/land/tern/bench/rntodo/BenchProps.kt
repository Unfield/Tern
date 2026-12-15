package land.tern.bench.rntodo

import android.os.Bundle

/**
 * BenchProps makes the root component's props from the launch arguments, as
 * examples/native-todo's TernSetup does for Tern Native. Without any the app
 * starts with its own defaults (3 todos, 1000 rows, the todo tab).
 */
object BenchProps {
  fun fromArguments(args: List<String>): Bundle? {
    fun arg(name: String): String? = args.indexOf(name).takeIf { it >= 0 && it + 1 < args.size }?.let { args[it + 1] }
    val props = Bundle()
    arg("-todos")?.toIntOrNull()?.let { props.putParcelableArrayList("todos", todos(it)) }
    arg("-rows")?.toIntOrNull()?.let { props.putInt("rows", it) }
    arg("-tab")?.let { props.putString("tab", it) }
    arg("-remote")?.let { props.putString("remote", it) }
    return if (props.isEmpty) null else props
  }

  private fun todos(n: Int): ArrayList<Bundle> {
    val first = listOf("Release v1.30 schreiben", "Tern Native: Phase 1", "Simulator-Screenshots")
    return ArrayList((0 until n).map { i ->
      Bundle().apply {
        putInt("id", i + 1)
        putString("title", if (i < first.size) first[i] else "Aufgabe ${i + 1} mit etwas längerem Titel")
        putBoolean("done", if (i < first.size) i == 0 else i % 3 == 0)
      }
    })
  }
}
