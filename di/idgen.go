package di

import (
	"github.com/google/wire"
	"github.com/ildoo-app/go-packages/idgen"
)

var IdgenProvider = wire.NewSet(
	idgen.New,
)
