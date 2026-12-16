# create-tern

Creates a [Tern](https://github.com/Unfield/Tern) app: Svelte on the client, Go on the server.

```sh
npm create tern@latest
```

It asks where to put the project and whether to start with a bare app (`minimal`, `blog` or `api`, optionally with Tern UI) a full one (`saas`: accounts, a dashboard and settings) or a native one (`native`: an app for the web, iOS and Android with a list, a detail page, a form and tabs), then whether to create a git repository and install packages. To skip the questions, pass a directory and flags:

```sh
npm create tern@latest my-app -- -template blog -ui -git -install
npm create tern@latest my-product -- -template saas -git -install
npm create tern@latest my-app -- -template native -git -install
```

Tern needs [Go](https://go.dev/dl/). This package runs `tern new` from the matching Tern release, the same as:

```sh
go run github.com/Unfield/Tern/cmd/tern@latest new my-app
```
