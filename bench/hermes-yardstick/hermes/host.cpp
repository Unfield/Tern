// hermes-host replays a yardstick trace (see ../trace) in Hermes, React
// Native's JavaScript engine, through JSI: the same native-todo bundle,
// the same calls into its global app, and a stub host function that
// answers as cmd/replay's does. No layout, no views: only JavaScript.
//
//   hermes-host -bundle app.js|app.hbc -trace trace.txt -engine NAME
//               [-o out.json] [-warmup 1] [-passes 1]
//               [-gcstats 1]
//
// Each call's time is the call into app[name], the microtasks Hermes runs
// after it (drainMicrotasks) and its result as a UTF-8 std::string; the
// result's length must be the recorded one. It writes the samples (µs)
// as JSON, in cmd/replay's format.

#include <hermes/hermes.h>
#include <jsi/instrumentation.h>
#include <jsi/jsi.h>

#include <chrono>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <fstream>
#include <iostream>
#include <map>
#include <memory>
#include <sstream>
#include <string>
#include <vector>

namespace jsi = facebook::jsi;
using Clock = std::chrono::steady_clock;

namespace {

// What the bundle needs that a bare Hermes runtime has not, as the
// QuickJS prelude in mobile/dev gives it: queueMicrotask (Hermes has it
// with the microtask queue on; a fallback otherwise) and console, which
// goes nowhere except errors.
const char *kPrelude = R"JS(
globalThis.queueMicrotask ??= (f) => { Promise.resolve().then(f); };
(() => {
  const show = (v) => {
    if (typeof v === 'string') return v;
    if (v instanceof Error) return v.stack ? v.name + ': ' + v.message + '\n' + v.stack : String(v);
    try { const s = JSON.stringify(v); return s === undefined ? String(v) : s; } catch { return String(v); }
  };
  const quiet = () => {};
  const loud = (...a) => __yardstick_log(a.map(show).join(' '));
  globalThis.console = { log: quiet, info: quiet, debug: quiet, warn: loud, error: loud };
})();
)JS";

class FileBuffer : public jsi::Buffer {
 public:
  explicit FileBuffer(std::string data) : data_(std::move(data)) {}
  size_t size() const override { return data_.size(); }
  const uint8_t *data() const override {
    return reinterpret_cast<const uint8_t *>(data_.data());
  }

 private:
  std::string data_;
};

std::string readFile(const std::string &path) {
  std::ifstream f(path, std::ios::binary);
  if (!f) {
    std::cerr << "hermes-host: can't read " << path << "\n";
    std::exit(1);
  }
  std::stringstream ss;
  ss << f.rdbuf();
  return ss.str();
}

struct Arg {
  bool isNum = false;
  double num = 0;
  std::string str;
};

struct Record {
  char kind = 0;  // R, C or E
  std::string step, name;
  size_t len = 0;
  std::vector<Arg> args;
};

std::vector<Record> readTrace(const std::string &path) {
  std::ifstream f(path);
  if (!f) {
    std::cerr << "hermes-host: can't read " << path << "\n";
    std::exit(1);
  }
  std::vector<Record> out;
  std::string line;
  while (std::getline(f, line)) {
    if (line.empty()) continue;
    std::vector<std::string> fields;
    size_t start = 0;
    for (;;) {
      size_t tab = line.find('\t', start);
      fields.push_back(line.substr(start, tab == std::string::npos ? std::string::npos : tab - start));
      if (tab == std::string::npos) break;
      start = tab + 1;
    }
    Record r;
    r.kind = fields[0][0];
    if (r.kind == 'C') {
      r.step = fields[1];
      r.len = std::stoul(fields[2]);
      r.name = fields[3];
      for (size_t i = 4; i < fields.size(); i++) {
        Arg a;
        if (fields[i][0] == 'n') {
          a.isNum = true;
          a.num = std::strtod(fields[i].c_str() + 1, nullptr);
        } else {
          a.str = fields[i].substr(1);
        }
        r.args.push_back(std::move(a));
      }
    }
    out.push_back(std::move(r));
  }
  return out;
}

double us(Clock::duration d) {
  return std::chrono::duration<double, std::micro>(d).count();
}

// An app: a runtime with the bundle evaluated in it.
struct App {
  std::unique_ptr<facebook::hermes::HermesRuntime> rt;
  std::unique_ptr<jsi::Object> app;
};

App load(const std::shared_ptr<const jsi::Buffer> &bundle, const std::string &url, long *hostCalls) {
  // As React Native's new architecture runs Hermes: microtasks on, the
  // rest the defaults (the JIT off: React Native doesn't turn it on, iOS
  // doesn't allow it, and this build makes no difference with it on).
  auto config = ::hermes::vm::RuntimeConfig::Builder()
                    .withMicrotaskQueue(true)
                    .build();
  App a;
  a.rt = facebook::hermes::makeHermesRuntime(config);
  jsi::Runtime &rt = *a.rt;
  rt.global().setProperty(
      rt, "__yardstick_log",
      jsi::Function::createFromHostFunction(
          rt, jsi::PropNameID::forAscii(rt, "__yardstick_log"), 1,
          [](jsi::Runtime &rt, const jsi::Value &, const jsi::Value *args, size_t n) {
            if (n > 0) std::cerr << "js: " << args[0].toString(rt).utf8(rt) << "\n";
            return jsi::Value::undefined();
          }));
  // The stub host: cmd/replay's stub. Timers are not armed: the trace
  // has the ticks that delivered them.
  rt.global().setProperty(
      rt, "__tern_host",
      jsi::Function::createFromHostFunction(
          rt, jsi::PropNameID::forAscii(rt, "__tern_host"), 1,
          [hostCalls](jsi::Runtime &rt, const jsi::Value &, const jsi::Value *args, size_t n) -> jsi::Value {
            (*hostCalls)++;
            if (n == 0 || !args[0].isString()) return jsi::Value::undefined();
            std::string k = args[0].getString(rt).utf8(rt);
            if (k == "env") return jsi::String::createFromAscii(rt, R"({"languages":["en-US"],"online":true})");
            if (k == "media") return jsi::Value(false);
            if (k == "notify") return jsi::String::createFromAscii(rt, "default");
            return jsi::Value::null();
          }));
  rt.evaluateJavaScript(std::make_shared<jsi::StringBuffer>(kPrelude), "prelude.js");
  rt.evaluateJavaScript(bundle, url);
  rt.drainMicrotasks();
  a.app = std::make_unique<jsi::Object>(rt.global().getPropertyAsObject(rt, "app"));
  return a;
}

}  // namespace

int main(int argc, char **argv) {
  std::string bundlePath, tracePath, outPath, engine = "hermes";
  int warmup = 1, passes = 1;
  bool gcstats = false;
  for (int i = 1; i + 1 < argc; i += 2) {
    std::string k = argv[i], v = argv[i + 1];
    if (k == "-bundle") bundlePath = v;
    else if (k == "-trace") tracePath = v;
    else if (k == "-o") outPath = v;
    else if (k == "-engine") engine = v;
    else if (k == "-warmup") warmup = std::atoi(v.c_str());
    else if (k == "-passes") passes = std::atoi(v.c_str());
    else if (k == "-gcstats") gcstats = v == "1";
    else {
      std::cerr << "hermes-host: unknown flag " << k << "\n";
      return 2;
    }
  }
  if (bundlePath.empty() || tracePath.empty()) {
    std::cerr << "usage: hermes-host -bundle app.js|app.hbc -trace trace.txt [-engine name] [-o out.json] [-warmup n] [-passes n]\n";
    return 2;
  }
  auto bundle = std::make_shared<FileBuffer>(readFile(bundlePath));
  // Hermes bytecode starts with its magic number, 0x1F1903C103BC1FC6.
  static const uint8_t kMagic[8] = {0xc6, 0x1f, 0xbc, 0x03, 0xc1, 0x03, 0x19, 0x1f};
  bool bytecode = bundle->size() >= 8 && std::memcmp(bundle->data(), kMagic, 8) == 0;
  auto recs = readTrace(tracePath);

  long hostCalls = 0;
  std::map<std::string, std::vector<double>> samples;
  try {
    for (int pass = 0; pass < warmup + passes; pass++) {
      bool measured = pass >= warmup;
      App a;
      std::map<std::string, double> cur;
      for (size_t i = 0; i < recs.size(); i++) {
        const Record &r = recs[i];
        if (r.kind == 'R') {
          a.app.reset();
          a.rt.reset();
          auto t = Clock::now();
          a = load(bundle, bundlePath, &hostCalls);
          if (measured) samples["load"].push_back(us(Clock::now() - t));
        } else if (r.kind == 'C') {
          jsi::Runtime &rt = *a.rt;
          auto t = Clock::now();
          jsi::Function fn = a.app->getPropertyAsFunction(rt, r.name.c_str());
          std::vector<jsi::Value> args;
          args.reserve(r.args.size());
          for (const Arg &x : r.args) {
            if (x.isNum) args.emplace_back(x.num);
            else args.emplace_back(jsi::String::createFromUtf8(rt, x.str));
          }
          jsi::Value v = fn.callWithThis(rt, *a.app, static_cast<const jsi::Value *>(args.data()), args.size());
          rt.drainMicrotasks();
          std::string s = v.asString(rt).utf8(rt);
          double d = us(Clock::now() - t);
          if (s.size() != r.len) {
            std::cerr << "hermes-host: record " << i << " (" << r.name << "): " << s.size()
                      << " bytes, the trace has " << r.len << ": the engine did something else\n"
                      << s.substr(0, 400) << "\n";
            return 1;
          }
          if (r.step != "-") cur[r.step] += d;
          if (gcstats && measured && (i + 1 == recs.size() || recs[i + 1].kind == 'R')) {
            // The heap's statistics before the next engine: a scenario's.
            std::cerr << "after record " << i << " (" << r.step << "):";
            for (auto &[k, v] : rt.instrumentation().getHeapInfo(false)) std::cerr << " " << k << "=" << v;
            std::cerr << "\n";
          }
        } else if (r.kind == 'E') {
          if (measured)
            for (auto &[k, d] : cur) samples[k].push_back(d);
          cur.clear();
        }
      }
      a.app.reset();
      a.rt.reset();
    }
  } catch (const jsi::JSError &e) {
    std::cerr << "hermes-host: " << e.getMessage() << "\n" << e.getStack() << "\n";
    return 1;
  } catch (const jsi::JSIException &e) {
    std::cerr << "hermes-host: " << e.what() << "\n";
    return 1;
  }

  std::ostringstream o;
  o << "{\n \"engine\": \"" << engine << "\",\n \"note\": \""
    << (bytecode ? "Hermes bytecode (hermesc -O -emit-binary)" : "Hermes, the bundle's source")
    << "\",\n \"passes\": " << passes << ",\n \"hostCalls\": " << hostCalls << ",\n \"samples\": {";
  bool first = true;
  for (auto &[k, v] : samples) {
    o << (first ? "\n" : ",\n") << "  \"" << k << "\": [";
    first = false;
    for (size_t i = 0; i < v.size(); i++) o << (i ? "," : "") << v[i];
    o << "]";
  }
  o << "\n }\n}\n";
  if (outPath.empty()) {
    std::cout << o.str();
  } else {
    std::ofstream f(outPath);
    f << o.str();
  }
  return 0;
}
