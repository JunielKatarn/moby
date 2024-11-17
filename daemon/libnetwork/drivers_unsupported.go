//go:build !freebsd && !linux && !windows && !darwin

package libnetwork

import "github.com/moby/moby/v2/daemon/libnetwork/driverapi"

func registerNetworkDrivers(r driverapi.Registerer, store *datastore.Store, pms *drvregistry.PortMappers, driverConfig func(string) map[string]any) error {
	return nil
}
