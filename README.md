# go-rememberthemilk

[![Testing](https://github.com/andygrunwald/go-rememberthemilk/actions/workflows/testing.yml/badge.svg?branch=main)](https://github.com/andygrunwald/go-rememberthemilk/actions/workflows/testing.yml)

Go SDK / Client library for [Remember The Milk (To-do list and task management)](https://www.rememberthemilk.com/).

## Installation

It is go gettable

```sh
go get github.com/andygrunwald/go-rememberthemilk
```

## Usage

You need an [API key and a shared secret](https://www.rememberthemilk.com/services/api/keys.rtm).
The [authentication example](./examples/authentication/main.go) shows how to get an authentication token.

```go
package main

import (
	"context"
	"fmt"

	"github.com/andygrunwald/go-rememberthemilk"
)

func main() {
	client := rememberthemilk.NewClient("<api-key>", "<shared-secret>", "<authentication-token>", nil)

	lists, _, err := client.Lists.GetList(context.Background())
	if err != nil {
		panic(err)
	}

	for _, list := range lists {
		fmt.Println(list.Name)
	}
}
```

## Supported API methods

This library covers only a part of the Remember The Milk API:

| API method | Go method |
|---|---|
| `rtm.auth.getFrob` | `client.Authentication.GetFrob` |
| `rtm.auth.getToken` | `client.Authentication.GetToken` |
| `rtm.contacts.getList` | `client.Contacts.GetList` |
| `rtm.lists.getList` | `client.Lists.GetList` |
| `rtm.tags.getList` | `client.Tags.GetList` |
| `rtm.tasks.add` | `client.Tasks.Add` |
| `rtm.test.login` | `client.Test.Login` |
| `rtm.timelines.create` | `client.Timelines.Create` |

## API

Please have a look at the [GoDoc documentation](https://pkg.go.dev/github.com/andygrunwald/go-rememberthemilk) for a detailed API description.

The [Remember The Milk API v2 documentation](https://www.rememberthemilk.com/services/api/) was the base document for this package.

## Examples

The [`examples`](./examples/)-Folder contains a few examples on how to use and work with this library.

## License

This project is released under the terms of the [MIT license](./LICENSE).
