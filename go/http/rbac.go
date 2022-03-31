package http

import (
	"github.com/github/orchestrator/go/inst"
	"net/http"
)

func (api *HttpAPI) isClusterVisible(req *http.Request, cluster string) bool {
	if isAuthorizedForAction(req, "") {
		return true
	}
	username := getProxyIDUser(req)
	return api.CMDBApi.HasAccess(username, cluster)

}

func (api *HttpAPI) filterData(req *http.Request, data interface{}) interface{} {
	if isAuthorizedForAction(req, "") {
		return data
	}
	username := getProxyIDUser(req)
	switch data.(type) {
	case string:
		if api.CMDBApi.HasAccess(username, data.(string)) {
			return data
		} else {
			return ""
		}
	case []string:
		nr := make([]string, 0)
		for _, v := range data.([]string) {
			if api.CMDBApi.HasAccess(username, v) {
				nr = append(nr, v)
			}
			return nr
		}
	case []inst.ClusterInfo:
		nr := make([]inst.ClusterInfo, 0)
		for _, v := range data.([]inst.ClusterInfo) {
			if api.CMDBApi.HasAccess(username, v.ClusterName) {
				nr = append(nr, v)
			}
			return nr
		}
	case inst.ClusterInfo:
		if api.CMDBApi.HasAccess(username, data.(inst.ClusterInfo).ClusterName) {
			return data
		} else {
			return nil
		}
	case *inst.ClusterInfo:
		if api.CMDBApi.HasAccess(username, data.(*inst.ClusterInfo).ClusterName) {
			return data
		} else {
			return nil
		}

	case []inst.ClusterPoolInstance:
		nr := make([]inst.ClusterPoolInstance, 0)
		for _, v := range data.([]inst.ClusterPoolInstance) {
			if api.CMDBApi.HasAccess(username, v.ClusterName) {
				nr = append(nr, v)
			}
			return nr
		}
	// TODO
	case inst.ClusterPoolInstance:
		if api.CMDBApi.HasAccess(username, data.(*inst.ClusterPoolInstance).ClusterName) {
			return data
		} else {
			return nil
		}
	case *inst.ClusterPoolInstance:
		if api.CMDBApi.HasAccess(username, data.(*inst.ClusterPoolInstance).ClusterName) {
			return data
		} else {
			return nil
		}
	}
	return data
}
