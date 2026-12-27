module yardstick

go 1.26.0

require (
	github.com/Unfield/Tern v0.0.0
	nativetodo v0.0.0
)

require (
	github.com/dlclark/regexp2/v2 v2.16.1 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	modernc.org/libc v1.83.0 // indirect
	modernc.org/libquickjs v0.16.0 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.13.1 // indirect
	modernc.org/quickjs v0.28.0 // indirect
)

replace (
	github.com/Unfield/Tern => ../..
	nativetodo => ../../examples/native-todo
)
