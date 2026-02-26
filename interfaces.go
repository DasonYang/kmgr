package kmgr

import "github.com/gin-gonic/gin"

type ConfigInterface interface {
	Get(string) interface{}
}

type ManagerInterface interface {
	Init()
	Validate() error
	Route(*gin.Engine)
	Finalize()
}

type RequireDataProviderInterface interface {
	GetRequireDataProvider() []string
	SetDataProvider(interface{})
}

type NotifierInterface interface {
	GetListen() []string
}

type NotifyHostInterface interface {
	SetNotifier(interface{})
}
