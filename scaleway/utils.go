package scaleway

import (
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
	return strings.HasPrefix(node.Spec.ProviderID, ProviderName+"://"+InstanceTypeExternal+"/")
}
