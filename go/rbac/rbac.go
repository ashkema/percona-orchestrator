package rbac

import (
	"fmt"

	"log"
	"net/http"

	"github.com/openark/orchestrator/go/agent"
	"github.com/openark/orchestrator/go/config"
	"github.com/openark/orchestrator/go/inst"
)

var RBAC = NewRBAC()

func (c *RBACApi) GetUser(req *http.Request) string {
	for _, user := range req.Header[config.Config.RBACAuthHeader] {
		return fmt.Sprintf("%s %v", user, c.getUserGroupsByRequest(req))
	}
	return ""
}

func (c *RBACApi) IsClusterVisible(req *http.Request, cluster string) bool {
	if c.canViewAny(req) {
		return true
	}
	for _, g := range c.getUserGroupsByRequest(req) {
		for _, g1 := range c.GetGroupsByHosts(cluster) {
			if g == g1 {
				return true
			}
		}
	}
	return false
}

func (c *RBACApi) isClusterVisible(groups []string, cluster string) bool {
	log.Printf("[RBAC] test %s agains %v\n", cluster, groups)
	for _, g := range groups {
		for _, g1 := range c.GetGroupsByHosts(cluster) {
			if g == g1 {
				return true
			}
		}
	}
	return false
}

func (c *RBACApi) FilterData(req *http.Request, data interface{}) interface{} {
	log.Printf("[RBAC] FilterData: %T\n", data)
	if c.canViewAny(req) {
		log.Printf("[RBAC] canViewAny == ok\n")
		return data
	}
	groups := c.getUserGroupsByRequest(req)
	if len(groups) == 0 {
		return false
	}
	if arr, ok := data.([]inst.ClusterInfo); ok {
		log.Printf("[RBAC] FilterData([]ClusterInfo{})")
		ret := make([]inst.ClusterInfo, 0)
		for _, ci := range arr {
			if c.isClusterVisible(groups, ci.ClusterName) {
				ret = append(ret, ci)
			}
		}
		return ret
	}
	if arr, ok := data.([]string); ok {
		log.Printf("[RBAC] FilterData([]string{})")
		ret := make([]string, 0)
		for _, ci := range arr {
			if c.isClusterVisible(groups, ci) {
				ret = append(ret, ci)
			}
		}
		return ret
	}
	if arr, ok := data.([]inst.ClusterPoolInstance); ok {
		log.Printf("[RBAC] FilterData([]ClusterPoolInstance{})")
		ret := make([]inst.ClusterPoolInstance, 0)
		for _, ci := range arr {
			if c.isClusterVisible(groups, ci.ClusterName) {
				ret = append(ret, ci)
			}
		}
		return ret
	}
	if arr, ok := data.([]*inst.Instance); ok {
		log.Printf("[RBAC] FilterData([]*Instance{})")
		ret := make([]*inst.Instance, 0)
		for _, ci := range arr {
			if c.isClusterVisible(groups, ci.ClusterName) {
				ret = append(ret, ci)
			}
		}
		return ret
	}
	if arr, ok := data.([]*agent.Agent); ok {
		log.Printf("[RBAC] FilterData([]*Agent{})")
		ret := make([]*agent.Agent, 0)
		for _, ci := range arr {
			if c.isClusterVisible(groups, ci.Info.Hostname) {
				ret = append(ret, ci)
			}
		}
		return ret
	}
	if arr, ok := data.([]interface{}); ok {
		log.Printf("[RBAC] FilterData([]interface{})")
		return c.filterDataArray(arr, groups)
	} else {
		log.Printf("[RBAC] FilterData - not an array")
	}
	switch data.(type) {
	case string:
		log.Printf("[RBAC] FilterData(string{})")
		if c.isClusterVisible(groups, data.(string)) {
			return data
		} else {
			return ""
		}
	case inst.ClusterInfo:
		if c.isClusterVisible(groups, data.(inst.ClusterInfo).ClusterName) {
			return data
		} else {
			return nil
		}
	case *inst.ClusterInfo:
		if c.isClusterVisible(groups, data.(*inst.ClusterInfo).ClusterName) {
			return data
		} else {
			return nil
		}
	case inst.ClusterPoolInstance:
		if c.isClusterVisible(groups, data.(*inst.ClusterPoolInstance).ClusterName) {
			return data
		} else {
			return nil
		}
	case *inst.ClusterPoolInstance:
		if c.isClusterVisible(groups, data.(*inst.ClusterPoolInstance).ClusterName) {
			return data
		} else {
			return nil
		}
	case agent.Agent:
		if c.isClusterVisible(groups, data.(agent.Agent).Info.Hostname) {
			return data
		} else {
			return nil
		}
	}
	return data
}

func (c *RBACApi) filterDataArray(data []interface{}, groups []string) []interface{} {
	ret := make([]interface{}, 0)
	for _, elem := range data {
		switch elem.(type) {
		case string:
			if c.isClusterVisible(groups, elem.(string)) {
				ret = append(ret, elem)
			}
		case inst.ClusterInfo:
			if c.isClusterVisible(groups, elem.(inst.ClusterInfo).ClusterName) {
				ret = append(ret, elem)
			}
		case inst.ClusterPoolInstance:
			if c.isClusterVisible(groups, elem.(inst.ClusterPoolInstance).ClusterName) {
				ret = append(ret, elem)
			}

		}

	}
	return ret

}
