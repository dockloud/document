package auth

import serviceauth "github.com/dockloud/service-auth/core"

type ServicePrincipal struct {
	ID   string
	Name string
}

func PrincipalToTransport(p ServicePrincipal) serviceauth.Principal {
	return serviceauth.Principal{
		Service: p.Name,
		KeyID:   p.ID,
	}
}

func PrincipalToDomain(p serviceauth.Principal) ServicePrincipal {
	return ServicePrincipal{
		ID:   p.KeyID,
		Name: p.Service,
	}
}
