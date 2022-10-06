<!-- markdown-toc start - Don't edit this section. Run M-x markdown-toc-refresh-toc -->
**Table of Contents**

- [The golang CMDBng client library](#the-golang-cmdbng-client-library)
    - [Quick start](#quick-start)
    - [Client configuration](#client-configuration)
        - [Environment variables](#environment-variables)
        - [Main configuration settings](#main-configuration-settings)
        - [Automatic reconnection settings](#automatic-reconnection-settings)
        - [Logging](#logging)
        - [Retrieve a OAuth2 info](#retrieve-a-oauth2-info)
    - [Requests](#requests)
        - [Raw requests](#raw-requests)
        - [shurcool struct based queries](#shurcool-struct-based-queries)
            - [queries](#queries)
            - [mutations](#mutations)
            - [enums](#enums)
    - [Subscriptions](#subscriptions)
        - [Parameters](#parameters)
        - [Example](#example)

<!-- markdown-toc end -->

# The golang CMDBng client library

API documentation available [here](https://cmdb.pages.gitlab.wgdp.io/go-cmdbng/pkg/gitlab.wgdp.io/cmdb/go-cmdbng.html).

## Quick start

**tl; dr**

cmdbng.wgtest.net example

* Set environment variables

```sh
export CMDBNG_USERNAME="v_pupkin@wargaming.net"
export CMDBNG_PASSWORD="password"
export CMDBNG_ENDPOINT="http://localhost:8080/v1/graphql"
```

* Write the code

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/shurcooL/graphql"
	cmdbng "gitlab.wgdp.io/cmdb/go-cmdbng"
)

type MyQuery struct {
	Application []struct {
		Name graphql.String
	} `graphql:"application(limit:10)"`
}

func main() {
	client := cmdbng.NewClient(context.Background())
    if err := client.Connect(); err != nil {
        panic(err)
    }
	dest := make(map[string]interface{})
	client.RawRequest(`
{
  application(limit:10) {
    name
  }
}
`, &dest, nil)

	data, _ := json.Marshal(dest)
	fmt.Println("Raw query response")
	fmt.Println(string(data))

	q := MyQuery{}
	if err := client.Request(&q, nil); err != nil {
		panic(err)
	}

	resp, _ := json.Marshal(q)
	fmt.Println("shurcool query response")
	fmt.Println(string(resp))
}
```

* Build

```
go get
go build -o test
```

* Run
```
./test
Raw query response
{"application":[{"name":"cn2-sentry.worldoftanks.cn"},{"name":"grafana.wargaming.net"},{"name":"sentry-wotblitzcn1.wdo.io"},{"name":"autobot.prod"},{"name":"coroner"},{"name":"stg-myorch"},{"name":"tableau.prod"},{"name":"ed-ks1"},{"name":"ix-ks1"},{"name":"jenkins.wdo.io"}]}
shurcool query response
{"Application":[{"Name":"cn2-sentry.worldoftanks.cn"},{"Name":"grafana.wargaming.net"},{"Name":"sentry-wotblitzcn1.wdo.io"},{"Name":"autobot.prod"},{"Name":"coroner"},{"Name":"stg-myorch"},{"Name":"tableau.prod"},{"Name":"ed-ks1"},{"Name":"ix-ks1"},{"Name":"jenkins.wdo.io"}]}
```

## Client configuration

### Environment variables

You can do some changes via environment variables

* `CMDBNG_USERNAME` - domain login
* `CMDBNG_PASSWORD` - domain password
* `CMDBNG_CLIENT_ID` - CMDBng OAuth2 client ID(default: **51fa9311-cedc-4d39-bcbc-52a850853d93**)
* `CMDBNG_RESOURCE` - CMDBng OAuth2 resource(default: **cmdbng.wgtest.net**)
* `CMDBNG_OAUTH2_TOKEN_URL` - CMDBng OAuth2 token URL(default: **https://sso.wargaming.net/adfs/oauth2/token**)
* `CMDBNG_ENDPOINT` = CMDBng graphql endpoint URL(default: **https://cmdbng.wgtest.net/v1/graphql**)

### Main configuration settings

First you need to initialize a new `*cmdbng.Client`

```go
ctx := context.background()
client := cmdbng.NewClient(ctx)
```

Second. You need to retrieve a token from the SSO and initialize an OAuth2 client.
Probably, you need to set username and password from the `*cmdbng.Client` methods(see below).

```go
if err := client.Connect(); err != nil {
    panic(err)
}
```

Now, you can set a lot of settings

* Add or delete a header from request

```go
client.AddHeader("X-Custom-Header", "value")
client.DelHeader("X-Custom-Header")
```

* Set an graphql endpoint address(default: **https://cmdbng.wgtest.net/v1/graphql**)

```go
client.SetAddress("https://cmdbng-dev.wgtest.net/v1/graphql")
```

* Set username and password

```go
client.SetUsername("v_pupkin@wargaming.net").SetPassword("password")
```

* Set the OAuth2 client ID(default: **51fa9311-cedc-4d39-bcbc-52a850853d93**) and resource(default: **cmdbng.wgtest.net**)

```go
client.SetClientID("8c7ef9da-f7ff-4b38-bf0b-7ace932c244c").SetResource("cmdbng-dev.wgtest.net")
```

* Set the OAuth2 token endpoint

```go
client.SetEndpoint("https://sso.local/oauth2/token")
```

### Automatic reconnection settings

Sometimes ADFS return an `MSIS9615` error. `*Client` tries to reconnect by default. You can change this
by `Autoreconnect` method

```go
client.Autoreconnect(false)
```

Default settings for the reconnection process:


* Total number of tries. Default to 10. Change it with a `SetReconnectTriesCount`

```go
client.SetReconnectTriesCount(3)
```

* Time to wait before another try. Defaults to 2 second. Change it with `SetReconnectWaitTime`

```go
client.SetReconnectWaitTime(60 * time.Second)
```

### Logging

* Enable the logging

```go
cmdbng.EnableLogging(true)
```

* Set custom logger

```go
logger := logrus.New()
cmdbng.SetLogger(logger)
```

You logger must implement the `Logger` interface:

```go
type Logger interface {
	Info(args ...interface{})
	Infof(format string, args ...interface{})

	Warn(args ...interface{})
	Warnf(format string, args ...interface{})

	Error(args ...interface{})
	Errorf(format string, args ...interface{})
}
```

### Retrieve a OAuth2 info

There is two methods to retrieve a OAuth2 information: the config and a token.

To get a config you must to use `GetConfig()` method:

```go
config := client.GetConfig()
fmt.Println(config.Endpoint)
```

To get a current token use `GetToken()` method:

```go
token := client.GetToken()
fmt.Println(token.AccessToken)
```

## Requests

### Raw requests

You can run a raw graphql requests with a `RawRequest` method

```go
type Application struct {
    Name string
}
type Response map[string][]Application

client := cmdbng.NewClient(context.TODO())

response := make(Response)
request := `{application(limit:10) { name }}`
if err := client.RawRequest(request, &response, nil); err != nil {
  panic(err)
}
fmt.Println(response)
```

### shurcool struct based queries

See the upstream [documentation](https://github.com/shurcooL/graphql#simple-query).

#### queries

Example:

```go
type MyQuery struct {
	Application []struct {
		Name graphql.String
	} `graphql:"application(limit:10)"`
}

q := MyQuery{}
if err := client.Request(&q, nil); err != nil {
    panic(err)
}
```

#### mutations

```go
var m struct {
	CreateReview struct {
		Stars      graphql.Int
		Commentary graphql.String
	} `graphql:"createReview(episode: $ep, review: $review)"`
}
variables := map[string]interface{}{
	"ep": starwars.Episode("JEDI"),
	"review": starwars.ReviewInput{
		Stars:      graphql.Int(5),
		Commentary: graphql.String("This is a great movie!"),
	},
}

err := client.Mutate(&m, variables)
if err != nil {
	// Handle error.
}
```

#### enums

See the enums list in the [Confluence](https://confluence.wargaming.net/display/GLMNT/%5BCMDB+NG%5D+ENUM+List)

To create a new Enum call `cmdbng.NewEnum("ENUM_TYPE", "ENUM_VALUE")`
```go
    var data struct {
		InsertServiceProvider struct {
			Id int
		} `graphql:"insert_service_provider_one(object: {name:$name, provider:$provider, cluster: $cluster, zone: $zone})"`
	}
	variables := map[string]interface{}{
		"name":     graphql.String("test"),
		"provider": cmdbng.NewEnum("service_provider_enum_enum", "ansible"),
		"cluster":  graphql.String("test"),
		"zone":     graphql.String("test"),
	}
```

## Subscriptions

To make a GraphQL subscription, you need to define a corresponding Go type.

For example, to make the following GraphQL query:

```graphql
subscription {
    server {
        hostname
    }
}
```

You can define this variable:

```go
var subscription struct {
    Server {
        Hostname
    }
}
```

Then call client.Subscribe:

```go
sc := client.Subscribe(subscription, nil)
defer sc.Close()
```

<!-- TODO add example with the variables -->

### Parameters

*Timeouts*

You can set timeouts through environment variables

| Name                               | Default value | Description                                   |
|:-----------------------------------|:--------------|:----------------------------------------------|
| CMDBNG_SUBSCRIPTIONS_TIMEOUT       | 10 seconds    | read timeout                                  |
| CMDBNG_SUBSCRIPTIONS_RETRY_TIMEOUT | 10 seconds    | timeout before retrying a request after error |


*Logging*

For enable event logging call the `cmdbng.EnableSubscriptionLogging`:

```go
cmdbng.EnableSubscriptionLogging(true)
```

### Example

```go
func waitForChanges() {
    var subscription struct {
        Application {
            Name `graphql:"name"`
            Id   `graphql:"id"`
        } `graphql:"application(limit:1,order_by:{id:desc})"` // receive only last changed record
    }

    var response struct {
        Application []struct{} {
            Name string `json:"name"`
            Id   int64  `json:"id"`
        } `json:"application"`
    }

    // Initialize a subscriptions client
    sc := client.Subscribe(subscription, nil)
    // Do not forget to close the subscription client
    // and shut down a goroutine
    defer sc.Close()

    for {
        // waiting for the bytes from the subscription
        data := <- sc.Stream

        if err := json.Unmarshal(data, &response); err != nil {
            panic(err)
        }

        if len(response.Application) > 0 && response.Application[0].Name == wantedName {
            do(response.Application[0].Id)
            break
        }
    }
}
```
