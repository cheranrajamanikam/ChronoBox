package main

import (
	"github.com/cheranrajamanikam/ChronoBox/bundles"
	"github.com/cheranrajamanikam/ChronoBox/internal/api"
	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
)

func init() {
	extraBundleOpener = func(idOrPath string) (*bundle.Reader, error) {
		return bundles.OpenEmbedded(idOrPath)
	}
	extraBundleLoader = func(reg *api.BundleRegistry) error {
		paths, err := bundles.MaterializeAll("")
		if err != nil {
			return err
		}
		for _, p := range paths {
			r, err := bundle.Open(p)
			if err != nil {
				return err
			}
			if err := reg.Register(r); err != nil {
				_ = r.Close()
				return err
			}
		}
		return nil
	}
}
