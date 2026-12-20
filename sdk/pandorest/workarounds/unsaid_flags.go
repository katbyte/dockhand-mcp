package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
)

// unsaidFlags marks the flags an answer leaves out to mean something other than no, so that the client keeps "not said" apart from false.
var unsaidFlags = pandorest.UndeclaredNulls(pandorest.About{
	Name:    Service + "-unsaid-flags",
	Service: Service,
	Bug:     "POST /api/registries/test declares authenticated a plain boolean and leaves it out when it was given no user name to try, which is not the registry turning one away",
}, "POST /api/registries/test authenticated")
