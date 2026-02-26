package kmgr

import (
	"github.com/gin-gonic/gin"
)

type KManager struct {
	managers map[string]any
}

func NewKManager() *KManager {
	return &KManager{
		managers: make(map[string]any),
	}
}

func (k KManager) NewManager(name string, mgr any) {
	k.managers[name] = mgr
}

func (k KManager) Finalize() {
	for _, v := range k.managers {
		v.(ManagerInterface).Finalize()
	}
}

func (k KManager) Register() {
	for _, v := range k.managers {
		if notifier, ok := v.(NotifierInterface); ok {
			for _, listen := range notifier.GetListen() {
				if host, ok := k.managers[listen]; ok {
					if notifyHost, ok := host.(NotifyHostInterface); ok {
						notifyHost.SetNotifier(v)
					}
				}
			}
		}
		if client, ok := v.(RequireDataProviderInterface); ok {
			for _, required := range client.GetRequireDataProvider() {
				if dataProvider, ok := k.managers[required]; ok {
					client.SetDataProvider(dataProvider)
				}
			}
		}
	}
}

func (k KManager) Validate() error {
	for _, v := range k.managers {
		if err := v.(ManagerInterface).Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (k KManager) Route(r *gin.Engine) {

	for _, v := range k.managers {
		v.(ManagerInterface).Route(r)
	}

}
