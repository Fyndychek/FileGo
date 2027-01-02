/*конфигурация файлового сервера*/
package config

type Server_start_config struct {
	Addr     string
	Base_dir string
}

func Load_config() (*Server_start_config, error) {

	conf := Server_start_config{
		Addr:     ":8080",
		Base_dir: "/",
	}
	var err error = nil

	return &conf, err
}
