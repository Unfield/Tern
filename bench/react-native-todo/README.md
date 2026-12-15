# react-native-todo

The React Native twin of `examples/native-todo` (Tern Native), for the
comparison in [docs/native-vs-react-native.md](../../docs/native-vs-react-native.md).
Same three screens, same data, same behaviour.

- React Native 0.89.1, made with `@react-native-community/cli init` (the
  plain CLI template, not Expo), Hermes and the New Architecture as the
  template sets them.
- `App.tsx` is the whole app. The 1000-row and todo lists are `FlatList`s
  with `keyExtractor`, memoized rows and stable callbacks; the 1000-row list
  has `getItemLayout`, since its rows have a fixed height.
- The controls core React Native no longer has come from the usual community
  packages: `@react-native-menu/menu` (the select: `UIMenu` on iOS, a popup
  menu on Android), `@react-native-community/slider`,
  `@react-native-community/datetimepicker`. Safe areas come from
  `react-native-safe-area-context`.
- Launch arguments set the props as for Tern's app: `-todos N`, `-rows N`,
  `-tab todos|rows|form` (iOS: process arguments; Android:
  `--es args "-todos 500"`). `-probe` turns on the measuring probe shared
  with Tern's app (`../native-vs-rn/probe`).

Build it with the harness (`../native-vs-rn/build.sh ios|android`), which
also makes the Android debug keystore the template would have committed.
