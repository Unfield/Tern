module nativetodo

go 1.26.0

require github.com/Unfield/Tern v0.0.0

require (
	github.com/dlclark/regexp2/v2 v2.14.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mobile v0.0.0-20261210021432-8278c22f72ca // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)

replace github.com/Unfield/Tern => ../..

tool (
	golang.org/x/mobile/cmd/gobind
	golang.org/x/mobile/cmd/gomobile
)
