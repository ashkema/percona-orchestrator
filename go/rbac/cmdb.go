package rbac

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/openark/orchestrator/go/config"
	"github.com/patrickmn/go-cache"
	"github.com/shurcooL/graphql"
	cmdbng "gitlab.wgdp.io/cmdb/go-cmdbng"
)

type RBACApi struct {
	cmdbCache   *cache.Cache
	cmdbCli     *cmdbng.Client
	rbacEnabled bool
}

/**
  Connect to CMDB or die
*/

func NewRBAC() *RBACApi {
	ret := &RBACApi{cmdbCache: cache.New(cache.NoExpiration, cache.DefaultExpiration), rbacEnabled: false}
	go func() {
		time.Sleep(10 * time.Second)
		ret.updateCache()
		t := time.Tick(50 * time.Minute)
		for range t {
			ret.updateCache()
		}
	}()
	return ret
}

func (c *RBACApi) updateCache() {
	log.Println("[RBAC] UpdateCache tick")
	c.login()
	if c.rbacEnabled {
		query := struct {
			OwnerMember []struct {
				Owner struct {
					Name graphql.String
				}
				Employee struct {
					Login graphql.String
				}
			} `graphql:"owner_member"`
		}{}
		if e := c.cmdbCli.Request(&query, nil); e == nil {
			vm := make(map[string][]string)
			for _, om := range query.OwnerMember {
				if om.Owner.Name == "" || om.Employee.Login == "" {
					continue
				}
				if om.Owner.Name == "mntsec" {
					// XXX TEST
					om.Owner.Name = "wdo"
				}
				if _, ok := vm[string(om.Employee.Login)]; ok {
					vm[string(om.Employee.Login)] = append(vm[string(om.Employee.Login)], string(om.Owner.Name))
				} else {
					vm[string(om.Employee.Login)] = []string{string(om.Owner.Name)}
				}
			}
			// go cache +1 h
			for k, v := range vm {
				k = keyUsername(k)
				c.cmdbCache.Set(k, v, time.Hour)
			}
		} else {
			log.Println("query1 error: ", e.Error())
		}
	}
	if c.rbacEnabled {
		query := struct {
			Server []struct {
				Hostname graphql.String
				Owner    struct {
					Name graphql.String
				}
				Responsible struct {
					Name graphql.String
				}
			}
		}{}
		if e := c.cmdbCli.Request(&query, nil); e == nil {
			for _, s := range query.Server {
				if s.Hostname == "" || s.Owner.Name == "" || s.Responsible.Name == "" {
					continue
				}
				c.cmdbCache.Set(keyHostname(string(s.Hostname)),
					[]string{string(s.Owner.Name), string(s.Responsible.Name)}, time.Hour)

			}
		} else {
			log.Println("query2 error: ", e.Error())
		}
	}

}

func (c *RBACApi) login() {
	cli := cmdbng.NewClient(context.Background())
	cli.SetUsername(config.Config.RBACCMDBConfig["Username"])
	cli.SetPassword(config.Config.RBACCMDBConfig["Password"])
	cli.SetClientID(config.Config.RBACCMDBConfig["ClientID"])
	cli.SetResource(config.Config.RBACCMDBConfig["Resource"])
	cli.SetAddress(config.Config.RBACCMDBConfig["Address"])
	if e := cli.Connect(); e != nil {
		log.Println("[RBAC] CMDBNG integration failed; RBAC disabled", e.Error())
		c.rbacEnabled = false
		c.cmdbCli = nil
	} else {
		c.rbacEnabled = true
		c.cmdbCli = cli
	}
}

func (c *RBACApi) GetGroupsByUser(username string) []string {
	username = keyUsername(username)
	if data, ok := c.cmdbCache.Get(username); ok && data != nil {
		log.Printf("[RBAC] GetGroupsByUser(%s) = %v\n", username, data)
		return data.([]string)
	}
	// update cache if necessary

	return []string{}
}

func (c *RBACApi) GetGroupsByHosts(hostname string) []string {
	hostname = keyHostname(hostname)
	if data, ok := c.cmdbCache.Get(hostname); ok && data != nil {
		return data.([]string)
	}
	return []string{}
}

func (c *RBACApi) HasAccess(username, hostname string) bool {
	u := c.GetGroupsByUser(username)
	h := c.GetGroupsByHosts(hostname)
	for _, gr1 := range h {
		for _, gr2 := range u {
			if gr1 == gr2 {
				return true
			}
		}
	}
	return false
}

func keyUsername(username string) string {
	username = strings.ToLower(username)
	if idx := strings.IndexByte(username, '@'); idx > 0 {
		username = username[:idx]
	}
	return strings.Join([]string{"user", username}, "_")

}

func keyHostname(hostname string) string {
	hostname = strings.ToLower(hostname)
	if idx := strings.IndexByte(hostname, '.'); idx > 0 {
		hostname = hostname[:idx]
	}
	return strings.Join([]string{"host", hostname}, "_")
}

func (c *RBACApi) GetUserGroupsByRequest(req *http.Request, forFrontendDisplay bool) []string {
	// Check if we already have groups, no need to contact CMDB
	if (config.Config.UseCAPGroups){
		// Take groups from cookie
		groupsCookie, err := req.Cookie("X-Forwarded-Groups")
		if err != nil {
			return []string{}
		}

		groups := strings.Split(strings.Trim(groupsCookie.Value, "[]"), " ")
		var groupsFormated []string

		// Remove ownermember- prefix if present
		for _, group := range groups {
			if forFrontendDisplay {
				if strings.HasPrefix(group, "ownermember-") {
					groupsFormated = append(groupsFormated, strings.TrimPrefix(group, "ownermember-"))
				}
			} else {
				groupsFormated = append(groupsFormated, strings.TrimPrefix(group, "ownermember-"))
			}
		}

		return groupsFormated
	} else {
		user, err := req.Cookie("username")
		if err != nil {
			return []string{}
		}
		return c.GetGroupsByUser(user.Value)
	}

	return []string{}
}

func (c *RBACApi) canViewAny(req *http.Request) bool {
	log.Printf("[RBAC] canViewAny? %v vs %v", config.Config.RBACRWGroups, c.GetUserGroupsByRequest(req, false))
	for _, g := range config.Config.RBACRWGroups {
		for _, g1 := range c.GetUserGroupsByRequest(req, false) {
			if g == g1 {
				return true
			}
		}
	}
	return false
}
