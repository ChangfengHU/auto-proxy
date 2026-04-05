package platform

func SetSystemProxy(host string, port int) error {
	return setSystemProxyImpl(host, port)
}

func UnsetSystemProxy() error {
	return unsetSystemProxyImpl()
}
