package cmdbng_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/shurcooL/graphql"
	cmdbng "gitlab.wgdp.io/cmdb/go-cmdbng"
)

func TestNewClient(t *testing.T) {
	type MyQuery struct {
		Application []struct {
			Name graphql.String
		} `graphql:"application(limit:10)"`
	}

	client := cmdbng.NewClient(context.Background())
	if err := client.Connect(); err != nil {
		t.Fatal(err)
	}
	dest := make(map[string]interface{})
	client.RawRequest(`
{
  application(limit:10) {
    name
  }
}
`, &dest, nil)

	data, err := json.Marshal(dest)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Raw query response: %s", string(data))
}
