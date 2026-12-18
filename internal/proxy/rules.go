package proxy

import (
	"encoding/json"
	"net/http"
	"path"

	"github.com/outscale/frieza/internal/common"
)

const (
	providerOAPI = "outscale_oapi"
	providerOKS  = "outscale_oks"
)

type item struct {
	typ common.ObjectType
	id  common.Object
}

type rule struct {
	op       string // matched against path.Base(req.URL.Path)
	provider string // "outscale_oapi" | "outscale_oks"
	extract  func(req, resp []byte) []item
}

// resp builds an extract func decoding the response body into T.
func resp[T any](pick func(*T) []item) func(req, resp []byte) []item {
	return func(req, resp []byte) []item {
		var v T
		if json.Unmarshal(resp, &v) != nil {
			return nil
		}
		return pick(&v)
	}
}

// reqOnly builds an extract func decoding the request body into T (response unused).
func reqOnly[T any](pick func(*T) []item) func(req, resp []byte) []item {
	return func(req, resp []byte) []item {
		var v T
		if json.Unmarshal(req, &v) != nil {
			return nil
		}
		return pick(&v)
	}
}

// reqResp builds an extract func decoding the request body into T and the response body into U.
func reqResp[T, U any](pick func(*T, *U) []item) func(req, resp []byte) []item {
	return func(req, resp []byte) []item {
		var t T
		var u U
		if json.Unmarshal(req, &t) != nil || json.Unmarshal(resp, &u) != nil {
			return nil
		}
		return pick(&t, &u)
	}
}

var rules = []rule{
	{op: "CreateVms", provider: providerOAPI, extract: resp(func(v *struct {
		Vms []struct {
			VmId string `json:"VmId"`
		} `json:"Vms"`
	},
	) []item {
		items := make([]item, 0, len(v.Vms))
		for _, vm := range v.Vms {
			items = append(items, item{"vm", vm.VmId})
		}
		return items
	})},
	{op: "CreateVolume", provider: providerOAPI, extract: resp(func(v *struct {
		Volume struct {
			VolumeId string `json:"VolumeId"`
		} `json:"Volume"`
	},
	) []item {
		return []item{{"volume", v.Volume.VolumeId}}
	})},
	{op: "CreateNet", provider: providerOAPI, extract: resp(func(v *struct {
		Net struct {
			NetId string `json:"NetId"`
		} `json:"Net"`
	},
	) []item {
		return []item{{"net", v.Net.NetId}}
	})},
	{op: "CreateSubnet", provider: providerOAPI, extract: resp(func(v *struct {
		Subnet struct {
			SubnetId string `json:"SubnetId"`
		} `json:"Subnet"`
	},
	) []item {
		return []item{{"subnet", v.Subnet.SubnetId}}
	})},
	{op: "CreateSecurityGroup", provider: providerOAPI, extract: resp(func(v *struct {
		SecurityGroup struct {
			SecurityGroupId string `json:"SecurityGroupId"`
		} `json:"SecurityGroup"`
	},
	) []item {
		return []item{{"security_group", v.SecurityGroup.SecurityGroupId}}
	})},
	{op: "CreateRouteTable", provider: providerOAPI, extract: resp(func(v *struct {
		RouteTable struct {
			RouteTableId string `json:"RouteTableId"`
		} `json:"RouteTable"`
	},
	) []item {
		return []item{{"route_table", v.RouteTable.RouteTableId}}
	})},
	{op: "CreateInternetService", provider: providerOAPI, extract: resp(func(v *struct {
		InternetService struct {
			InternetServiceId string `json:"InternetServiceId"`
		} `json:"InternetService"`
	},
	) []item {
		return []item{{"internet_service", v.InternetService.InternetServiceId}}
	})},
	{op: "CreateNatService", provider: providerOAPI, extract: resp(func(v *struct {
		NatService struct {
			NatServiceId string `json:"NatServiceId"`
		} `json:"NatService"`
	},
	) []item {
		return []item{{"nat_service", v.NatService.NatServiceId}}
	})},
	{op: "CreatePublicIp", provider: providerOAPI, extract: resp(func(v *struct {
		PublicIp struct {
			PublicIp string `json:"PublicIp"`
		} `json:"PublicIp"`
	},
	) []item {
		return []item{{"public_ip", v.PublicIp.PublicIp}}
	})},
	{op: "CreateNic", provider: providerOAPI, extract: resp(func(v *struct {
		Nic struct {
			NicId string `json:"NicId"`
		} `json:"Nic"`
	},
	) []item {
		return []item{{"nic", v.Nic.NicId}}
	})},
	{op: "CreateNetAccessPoint", provider: providerOAPI, extract: resp(func(v *struct {
		NetAccessPoint struct {
			NetAccessPointId string `json:"NetAccessPointId"`
		} `json:"NetAccessPoint"`
	},
	) []item {
		return []item{{"net_access_point", v.NetAccessPoint.NetAccessPointId}}
	})},
	{op: "CreateNetPeering", provider: providerOAPI, extract: resp(func(v *struct {
		NetPeering struct {
			NetPeeringId string `json:"NetPeeringId"`
		} `json:"NetPeering"`
	},
	) []item {
		return []item{{"net_peering", v.NetPeering.NetPeeringId}}
	})},
	{op: "CreateVpnConnection", provider: providerOAPI, extract: resp(func(v *struct {
		VpnConnection struct {
			VpnConnectionId string `json:"VpnConnectionId"`
		} `json:"VpnConnection"`
	},
	) []item {
		return []item{{"vpn_connection", v.VpnConnection.VpnConnectionId}}
	})},
	{op: "CreateVirtualGateway", provider: providerOAPI, extract: resp(func(v *struct {
		VirtualGateway struct {
			VirtualGatewayId string `json:"VirtualGatewayId"`
		} `json:"VirtualGateway"`
	},
	) []item {
		return []item{{"virtual_gateway", v.VirtualGateway.VirtualGatewayId}}
	})},
	{op: "CreateClientGateway", provider: providerOAPI, extract: resp(func(v *struct {
		ClientGateway struct {
			ClientGatewayId string `json:"ClientGatewayId"`
		} `json:"ClientGateway"`
	},
	) []item {
		return []item{{"client_gateway", v.ClientGateway.ClientGatewayId}}
	})},
	{op: "CreateImage", provider: providerOAPI, extract: resp(func(v *struct {
		Image struct {
			ImageId string `json:"ImageId"`
		} `json:"Image"`
	},
	) []item {
		return []item{{"image", v.Image.ImageId}}
	})},
	{op: "CreateSnapshot", provider: providerOAPI, extract: resp(func(v *struct {
		Snapshot struct {
			SnapshotId string `json:"SnapshotId"`
		} `json:"Snapshot"`
	},
	) []item {
		return []item{{"snapshot", v.Snapshot.SnapshotId}}
	})},
	{op: "CreateKeypair", provider: providerOAPI, extract: resp(func(v *struct {
		Keypair struct {
			KeypairName string `json:"KeypairName"`
		} `json:"Keypair"`
	},
	) []item {
		return []item{{"keypair", v.Keypair.KeypairName}}
	})},
	{op: "CreateLoadBalancer", provider: providerOAPI, extract: resp(func(v *struct {
		LoadBalancer struct {
			LoadBalancerName string `json:"LoadBalancerName"`
		} `json:"LoadBalancer"`
	},
	) []item {
		return []item{{"load_balancer", v.LoadBalancer.LoadBalancerName}}
	})},
	{op: "CreateFlexibleGpu", provider: providerOAPI, extract: resp(func(v *struct {
		FlexibleGpu struct {
			FlexibleGpuId string `json:"FlexibleGpuId"`
		} `json:"FlexibleGpu"`
	},
	) []item {
		return []item{{"flexible_gpu", v.FlexibleGpu.FlexibleGpuId}}
	})},
	{op: "CreateServerCertificate", provider: providerOAPI, extract: resp(func(v *struct {
		ServerCertificate struct {
			Name string `json:"Name"`
		} `json:"ServerCertificate"`
	},
	) []item {
		return []item{{"server_certificate", v.ServerCertificate.Name}}
	})},
	{op: "CreateCa", provider: providerOAPI, extract: resp(func(v *struct {
		Ca struct {
			CaId string `json:"CaId"`
		} `json:"Ca"`
	},
	) []item {
		return []item{{"ca", v.Ca.CaId}}
	})},
	{op: "CreateDhcpOptions", provider: providerOAPI, extract: resp(func(v *struct {
		DhcpOptionsSet struct {
			DhcpOptionsSetId string `json:"DhcpOptionsSetId"`
		} `json:"DhcpOptionsSet"`
	},
	) []item {
		return []item{{"dhcp_option", v.DhcpOptionsSet.DhcpOptionsSetId}}
	})},
	{op: "CreateApiAccessRule", provider: providerOAPI, extract: resp(func(v *struct {
		ApiAccessRule struct {
			ApiAccessRuleId string `json:"ApiAccessRuleId"`
		} `json:"ApiAccessRule"`
	},
	) []item {
		return []item{{"api_access_rule", v.ApiAccessRule.ApiAccessRuleId}}
	})},
	{op: "CreateUser", provider: providerOAPI, extract: resp(func(v *struct {
		User struct {
			UserName string `json:"UserName"`
		} `json:"User"`
	},
	) []item {
		return []item{{"user", v.User.UserName}}
	})},
	{op: "CreateUserGroup", provider: providerOAPI, extract: resp(func(v *struct {
		UserGroup struct {
			Name string `json:"Name"`
		} `json:"UserGroup"`
	},
	) []item {
		return []item{{"user_group", v.UserGroup.Name}}
	})},
	{op: "CreatePolicy", provider: providerOAPI, extract: resp(func(v *struct {
		Policy struct {
			Orn string `json:"Orn"`
		} `json:"Policy"`
	},
	) []item {
		return []item{{"policy", v.Policy.Orn}}
	})},
	{op: "CreateAccessKey", provider: providerOAPI, extract: reqResp(func(rq *struct {
		UserName string `json:"UserName"`
	}, rs *struct {
		AccessKey struct {
			AccessKeyId string `json:"AccessKeyId"`
		} `json:"AccessKey"`
	},
	) []item {
		if rq.UserName == "" {
			return []item{{"access_key", rs.AccessKey.AccessKeyId}}
		}
		return []item{{"user_access_key", rq.UserName + "," + rs.AccessKey.AccessKeyId}}
	})},
	{op: "CreatePolicyVersion", provider: providerOAPI, extract: reqResp(func(rq *struct {
		PolicyOrn string `json:"PolicyOrn"`
	}, rs *struct {
		PolicyVersion struct {
			VersionId string `json:"VersionId"`
		} `json:"PolicyVersion"`
	},
	) []item {
		return []item{{"policy_version", rq.PolicyOrn + "," + rs.PolicyVersion.VersionId}}
	})},
	{op: "LinkPolicy", provider: providerOAPI, extract: reqOnly(func(rq *struct {
		PolicyOrn string `json:"PolicyOrn"`
		UserName  string `json:"UserName"`
	},
	) []item {
		return []item{{"policy_link", "USER," + rq.PolicyOrn + "," + rq.UserName}}
	})},
	{op: "LinkManagedPolicyToUserGroup", provider: providerOAPI, extract: reqOnly(func(rq *struct {
		PolicyOrn     string `json:"PolicyOrn"`
		UserGroupName string `json:"UserGroupName"`
	},
	) []item {
		return []item{{"policy_link", "GROUP," + rq.PolicyOrn + "," + rq.UserGroupName}}
	})},
	{op: "clusters", provider: providerOKS, extract: resp(func(v *struct {
		Cluster struct {
			Id string `json:"id"`
		} `json:"Cluster"`
	},
	) []item {
		return []item{{"cluster", v.Cluster.Id}}
	})},
	{op: "projects", provider: providerOKS, extract: resp(func(v *struct {
		Project struct {
			Id string `json:"id"`
		} `json:"Project"`
	},
	) []item {
		return []item{{"project", v.Project.Id}}
	})},
}

// matchRule returns the rule for a request, or nil when the request is not a
// known creation call.
func matchRule(method, urlPath string) *rule {
	if method != http.MethodPost {
		return nil
	}
	op := path.Base(urlPath)
	for i := range rules {
		if rules[i].op == op {
			return &rules[i]
		}
	}
	return nil
}
