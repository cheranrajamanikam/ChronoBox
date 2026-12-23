package main

import (
	webui "github.com/cheranrajamanikam/ChronoBox/web"
)

func init() {
	extraSPAHandler = webui.SPAHandler()
}
