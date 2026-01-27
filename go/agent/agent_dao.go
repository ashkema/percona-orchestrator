/*
   Copyright 2014 Outbrain Inc.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package agent

import (
	// "crypto/tls"
	"encoding/json"
	// "errors"
	"fmt"
	// "io/ioutil"
	// "net"
	// "net/http"
	// "strings"
	// "sync"

	"github.com/openark/golib/log"
	"github.com/openark/golib/sqlutils"
	"github.com/openark/orchestrator/go/config"
	"github.com/openark/orchestrator/go/db"
	"github.com/openark/orchestrator/go/inst"
)

// NOTE: httpMethodFunc/httpClient/http helpers are already defined in agent_http.go
// type httpMethodFunc func(uri string) (resp *http.Response, err error)

//var SeededAgents chan *Agent = make(chan *Agent)

// NOTE: httpClient/httpClientMutex already defined in agent_http.go
// var httpClient *http.Client
// var httpClientMutex = &sync.Mutex{}

// NOTE: InitHttpClient is already defined in agent_http.go
// // InitHttpClient gets called once, and initializes httpClient according to config.Config
// func InitHttpClient() {
// 	httpClientMutex.Lock()
// 	defer httpClientMutex.Unlock()
//
// 	if httpClient != nil {
// 		return
// 	}
//
// 	httpTimeout := time.Duration(time.Duration(config.AgentHttpTimeoutSeconds) * time.Second)
// 	dialTimeout := func(network, addr string) (net.Conn, error) {
// 		return net.DialTimeout(network, addr, httpTimeout)
// 	}
// 	httpTransport := &http.Transport{
// 		TLSClientConfig:       &tls.Config{InsecureSkipVerify: config.Config.AgentSSLSkipVerify},
// 		Dial:                  dialTimeout,
// 		ResponseHeaderTimeout: httpTimeout,
// 	}
// 	httpClient = &http.Client{Transport: httpTransport}
// }

// NOTE: httpGet/httpPost are already defined in agent_http.go
// // httpGet is a convenience method for getting http response from URL, optionally skipping SSL cert verification
// func httpGet(url string) (resp *http.Response, err error) {
// 	return httpClient.Get(url)
// }
//
// // httpPost is a convenience method for posting text data
// func httpPost(url string, bodyType string, content string) (resp *http.Response, err error) {
// 	return httpClient.Post(url, bodyType, strings.NewReader(content))
// }

// NOTE: auditAgentOperation here is incorrect for the newer Agent struct (uses agent.Hostname / agent.MySQLPort)
// It should probably be agent.Info.Hostname / agent.Info.MySQLPort, but commenting out per request.
// // AuditAgentOperation creates and writes a new audit entry by given agent
// func auditAgentOperation(auditType string, agent *Agent, message string) error {
// 	instanceKey := &inst.InstanceKey{}
// 	if agent != nil {
// 		instanceKey = &inst.InstanceKey{Hostname: agent.Hostname, Port: int(agent.MySQLPort)}
// 	}
// 	return inst.AuditOperation(auditType, instanceKey, message)
// }

// NOTE: readResponse is already defined in agent_http.go
// // readResponse returns the body of an HTTP response
// func readResponse(res *http.Response, err error) ([]byte, error) {
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer res.Body.Close()
//
// 	body, err := ioutil.ReadAll(res.Body)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	if res.Status == "500" {
// 		return body, errors.New("Response Status 500")
// 	}
//
// 	return body, nil
// }

// SubmitAgent submits a new agent for listing
func SubmitAgent(hostname string, port int, token string) (string, error) {
	_, err := db.ExecOrchestrator(`
			replace
				into host_agent (
					hostname, port, token, last_submitted, count_mysql_snapshots
				) VALUES (
					?, ?, ?, NOW(), 0
				)
			`,
		hostname,
		port,
		token,
	)
	if err != nil {
		return "", log.Errore(err)
	}

	// Try to discover topology instances when an agent submits
	go DiscoverAgentInstance(hostname, port)

	return hostname, err
}

// If a mysql port is available, try to discover against it
func DiscoverAgentInstance(hostname string, port int) error {
	agent, err := ReadAgent(hostname)
	if err != nil {
		log.Errorf("Couldn't get agent for %s: %v", hostname, err)
		return err
	}

	instanceKey := &inst.InstanceKey{Hostname: agent.Info.Hostname, Port: agent.Info.MySQLPort}
	instance, err := inst.ReadTopologyInstance(instanceKey)
	if err != nil {
		log.Errorf("Failed to read topology for %v. err=%+v", instanceKey, err)
		return err
	}
	if instance == nil {
		log.Errorf("Failed to read topology for %v", instanceKey)
		return err
	}
	log.Infof("Discovered Agent Instance: %v", instance.Key)
	return nil
}

// NOTE: Duplicate function name later in file. Commenting out this version.
// Keep the other one (last_seen variant) unless your schema uses last_submitted.
// // ForgetLongUnseenAgents will remove entries of all agents that have long since been last seen.
// func ForgetLongUnseenAgents() error {
// 	_, err := db.ExecOrchestrator(`
// 			delete
// 				from host_agent
// 			where
// 				last_submitted < NOW() - interval ? hour`,
// 		config.Config.UnseenAgentForgetHours,
// 	)
// 	return err
// }

// NOTE: This function is broken: uses undefined whereCondition and args.
// Commenting out per request.
// // ReadOutdatedAgentsHosts returns agents that need to be updated
// func ReadOutdatedAgentsHosts() ([]string, error) {
// 	// readAgentsHosts reads agents hostnames from backend table applying filters
// 	res := []string{}
// 	query := fmt.Sprintf(`
// 		select
// 			hostname
// 		from
// 			host_agent
// 		%s
// 		`, whereCondition)
//
// 	err := db.QueryOrchestrator(query, args, func(m sqlutils.RowMap) error {
// 		res = append(res, m.GetString("hostname"))
// 		return nil
// 	})
// 	if err != nil {
// 		return res, fmt.Errorf("Unable to read agents hostnames: %+v", err)
// 	}
// 	return res, nil
// }

func readAgentsHosts(whereCondition string, args []interface{}) ([]string, error) {
	res := []string{}
	query := fmt.Sprintf(`
		select
			hostname
		from
			host_agent
		%s
		`, whereCondition)

	err := db.QueryOrchestrator(query, args, func(m sqlutils.RowMap) error {
		res = append(res, m.GetString("hostname"))
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("Unable to read agents hostnames: %+v", err)
	}
	return res, nil
}

// readAgentsInfo reads agents information from backend table
func readAgentsInfo(whereCondition string, args []interface{}, limit string) ([]*Agent, error) {
	res := []*Agent{}
	query := fmt.Sprintf(`
		select
			hostname,
			port,
			token,
			last_seen,
			mysql_port,
			status
		from
			host_agent
		%s
		order by
			hostname desc
		%s
		`, whereCondition, limit)
	err := db.QueryOrchestrator(query, args, func(m sqlutils.RowMap) error {
		agent := &Agent{Info: &Info{}, Data: &Data{}}
		agent.Info.Hostname = m.GetString("hostname")
		agent.Info.Port = m.GetInt("port")
		agent.Info.MySQLPort = m.GetInt("mysql_port")
		agent.Info.Token = m.GetString("token")
		agent.LastSeen = m.GetTime("last_seen")
		agent.Status = ToAgentStatus[m.GetString("status")]
		res = append(res, agent)
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("Unable to read agents info: %+v", err)
	}
	return res, nil
}

// readAgentsInfo reads agent information with agent data from backend table
func readAgents(whereCondition string, args []interface{}, limit string) ([]*Agent, error) {
	res := []*Agent{}
	query := fmt.Sprintf(`
		SELECT
			ha.hostname,
			ha.port,
			ha.token,
			ha.last_seen,
			ha.mysql_port,
			ha.status,
			ha.data,
			di.major_version,
			ifnull(ca.alias, di.cluster_name) as cluster_alias
		FROM
			host_agent ha
		LEFT JOIN database_instance di ON di.hostname = ha.hostname AND di.port = ha.mysql_port
		LEFT JOIN cluster_alias ca on ca.cluster_name = di.cluster_name
		%s
		ORDER BY
			cluster_alias ASC, ha.hostname ASC
		%s
		`, whereCondition, limit)
	err := db.QueryOrchestrator(query, args, func(m sqlutils.RowMap) error {
		agent := &Agent{Info: &Info{}, Data: &Data{}}
		agent.Info.Hostname = m.GetString("hostname")
		agent.Info.Port = m.GetInt("port")
		agent.Info.MySQLPort = m.GetInt("mysql_port")
		agent.Info.Token = m.GetString("token")
		agent.LastSeen = m.GetTime("last_seen")
		agent.Status = ToAgentStatus[m.GetString("status")]
		agent.ClusterAlias = m.GetString("cluster_alias")
		agent.MySQLVersion = m.GetString("major_version")
		err := json.Unmarshal([]byte(m.GetString("data")), agent.Data)
		if err != nil {
			return log.Errore(err)
		}
		res = append(res, agent)
		return nil
	})

	if err != nil {
		log.Errore(err)
	}
	return res, err
}

// registerAgent inserts info about agent to database
func (agent *Agent) registerAgent() error {
	agentData, err := json.Marshal(agent.Data)
	if err != nil {
		return log.Errore(err)
	}
	_, err = db.ExecOrchestrator(`
			replace
				into host_agent (
					hostname, port, token, last_seen, mysql_port, status, data
				) VALUES (
					?, ?, ?, ?, ?, ?, ?
				)
			`,
		agent.Info.Hostname,
		agent.Info.Port,
		agent.Info.Token,
		agent.LastSeen,
		agent.Info.MySQLPort,
		agent.Status.String(),
		agentData,
	)
	return err
}

// updateAgentLastChecked updates the last_check timestamp in the orchestrator backed database
// for a given agent
func (agent *Agent) updateAgentLastChecked() error {
	_, err := db.ExecOrchestrator(`
        	update
        		host_agent
        	set
        		last_checked = NOW()
			where
				hostname = ?`,
		agent.Info.Hostname,
	)
	return err
}

// NOTE: executeSeed as pasted is very likely broken vs current Agent struct and channel types.
// Commenting out per request.
// // executeSeed is *the* function for taking a seed. It is a complex operation of testing, preparing, re-testing
// // agents on both sides, initiating data transfer, following up, awaiting completion, diagnosing errors, claning up.
// func executeSeed(seedId int64, targetHostname string, sourceHostname string) error {
// 	...
// }

// updateAgentStatus updates a status of an agent
func (agent *Agent) updateAgentStatus() error {
	_, err := db.ExecOrchestrator(`
        	update
        		host_agent
        	set
        		status = ?
			where
				hostname = ?`,
		agent.Status.String(),
		agent.Info.Hostname,
	)
	return err
}

// updateAgentData updates the data in the orchestrator backend database
// for a given agent
func (agent *Agent) updateAgentData() error {
	agentData, err := json.Marshal(agent.Data)
	if err != nil {
		return log.Errore(err)
	}
	_, err = db.ExecOrchestrator(`
        	update
        		host_agent
        	set
				data = ?,
				status = ?,
				last_seen = ?
			where
				hostname = ?`,
		agentData,
		agent.Status.String(),
		agent.LastSeen,
		agent.Info.Hostname,
	)
	return err
}

// Keep THIS version (last_seen) unless your schema uses last_submitted.
func ForgetLongUnseenAgents() error {
	_, err := db.ExecOrchestrator(`
			delete
				from host_agent
			where
				last_seen < NOW() - interval ? hour`,
		config.Config.UnseenAgentForgetHours,
	)
	return err
}
