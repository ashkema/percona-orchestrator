package rbac

import (
	"github.com/github/orchestrator/go/inst"
	"net/http"
)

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
	if c.canViewAny(req) {
		return true
	}
	groups := c.getUserGroupsByRequest(req)
	if len(groups) == 0 {
		return false
	}
	switch data.(type) {
	case string:
		if c.isClusterVisible(groups, data.(string)) {
			return data
		} else {
			return ""
		}
	case []string:
		nr := make([]string, 0)
		for _, v := range data.([]string) {
			if c.isClusterVisible(groups, v) {
				nr = append(nr, v)
			}
			return nr
		}
	case []inst.ClusterInfo:
		nr := make([]inst.ClusterInfo, 0)
		for _, v := range data.([]inst.ClusterInfo) {
			if c.isClusterVisible(groups, v.ClusterName) {
				nr = append(nr, v)
			}
			return nr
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

	case []inst.ClusterPoolInstance:
		nr := make([]inst.ClusterPoolInstance, 0)
		for _, v := range data.([]inst.ClusterPoolInstance) {
			if c.isClusterVisible(groups, v.ClusterName) {
				nr = append(nr, v)
			}
			return nr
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
	}
	return data
}
