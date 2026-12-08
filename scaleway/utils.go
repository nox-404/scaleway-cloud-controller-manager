package scaleway

import (
	"net"
	"net/http"
	"strings"

	"github.com/scaleway/scaleway-sdk-go/scw"
	v1 "k8s.io/api/core/v1"
)

// is404Error returns true if err is an HTTP 404 error
func is404Error(err error) bool {
	switch newErr := err.(type) {
	case *scw.ResourceNotFoundError:
		return true
	case *scw.ResponseError:
		if newErr.StatusCode == http.StatusNotFound {
			return true
		}
	}

	return false
}

func isNodeExternal(node *v1.Node) bool {
	if node.Spec.ProviderID == "" {
		return true
	}
	return isExternalProviderID(node.Spec.ProviderID)
}

// isExternalProviderID returns true when the providerID belongs to a Kosmos external node.
// Such a providerID is generated at registration and references no Instance nor Baremetal
// resource: its localization is a placeholder rather than a zone, and its uuid is the node
// uuid created by the registration API, not the id of the machine running the node.
func isExternalProviderID(providerID string) bool {
	return strings.HasPrefix(providerID, ProviderName+"://"+InstanceTypeExternal+"/")
}

// nodePublicIP returns the public IP recorded in the node labels for Kosmos external nodes.
func nodePublicIP(node *v1.Node) (net.IP, bool) {
	address, ok := node.Labels[nodeLabelNodePublicIP]
	if !ok {
		return nil, false
	}

	ip := net.ParseIP(address)
	if ip == nil {
		return nil, false
	}

	return ip, true
}
