package config

type ConnCfg struct {
	Name    string
	Host    string
	Port    int
	Service string
	PassEnv string
}

var Conns = []ConnCfg{
	{Name: "DB1", Host: "localhost.local", Port: 1521, Service: "db1", PassEnv: "DB1_PASS"},
	// {Name: "DB2", Host: "localhost.local", Port: 1521, Service: "db2", PassEnv: "DB2_PASS"},

}
