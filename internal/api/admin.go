package api

import (
	"errors"
	"fmt"
	"os"

	"github.com/RevoTale/cms-go/internal/transport"
)

var errAdminDirectory = errors.New("cannot open configured static admin export")

func openStaticAdmin(directory, uploadOrigin, downloadOrigin string) (*transport.StaticAdmin, func(), error) {
	if directory == "" {
		return nil, func() {}, nil
	}

	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, nil, errAdminDirectory
	}

	closeRoot := func() { _ = root.Close() }

	admin, err := transport.NewStaticAdmin(root.FS(), uploadOrigin, downloadOrigin)
	if err != nil {
		closeRoot()

		return nil, nil, fmt.Errorf("load static admin: %w", err)
	}

	return admin, closeRoot, nil
}
