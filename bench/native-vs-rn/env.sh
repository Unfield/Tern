# Sourced by every harness script. It keeps caches, toolchains and build
# output on the external drive (BENCH_DISK), not on the internal disk.
# Override any variable before sourcing.

BENCH_DISK="${BENCH_DISK:-/Volumes/980 1TB}"
BENCH_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")/../.." && pwd)"
export BENCH_ROOT
export BENCH_CACHE="${BENCH_CACHE:-$BENCH_DISK/.cache/rn-bench}"

export npm_config_cache="${npm_config_cache:-$BENCH_DISK/.cache/npm}"
export GRADLE_USER_HOME="${GRADLE_USER_HOME:-$BENCH_DISK/.cache/gradle}"
export CP_HOME_DIR="${CP_HOME_DIR:-$BENCH_DISK/.cache/cocoapods}"
# Temporary files go on the external drive too, through a link without a
# space in its path: gomobile can't build in a directory with one, and the
# drive's name has one.
BENCH_TMP_REAL="$BENCH_DISK/.cache/tmp"
mkdir -p "$BENCH_TMP_REAL"
[ -L "$HOME/.tern-bench-tmp" ] || ln -s "$BENCH_TMP_REAL" "$HOME/.tern-bench-tmp"
export TMPDIR="$HOME/.tern-bench-tmp/"
export RCT_METRO_PORT="${RCT_METRO_PORT:-8081}"

# A Ruby for CocoaPods (Homebrew's portable Ruby, unpacked by
# setup-ruby.sh) and its gems.
export BENCH_RUBY="${BENCH_RUBY:-$BENCH_CACHE/ruby}"
export GEM_HOME="${GEM_HOME:-$BENCH_CACHE/gems}"
export GEM_PATH="$GEM_HOME"
export PATH="$GEM_HOME/bin:$BENCH_RUBY/bin:$PATH"

export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export JAVA_HOME="${JAVA_HOME:-$HOME/Library/Java/JavaVirtualMachines/jbr-17.0.14/Contents/Home}"
ADB="$ANDROID_HOME/platform-tools/adb"
EMULATOR="$ANDROID_HOME/emulator/emulator"
export ADB EMULATOR

export SIM_UDID="${SIM_UDID:-6C3B4731-F30A-48E2-AF53-ACDFD9B93E08}"
export AVD="${AVD:-tern36}"

export TERN_APP="$BENCH_ROOT/examples/native-todo"
export RN_APP="$BENCH_ROOT/bench/react-native-todo"
export RESULTS="$BENCH_ROOT/bench/native-vs-rn/results"
export DERIVED="${DERIVED:-$BENCH_CACHE/DerivedData}"

mkdir -p "$BENCH_CACHE" "$RESULTS"
