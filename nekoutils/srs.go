// NekoBox modification: function pointers for lazy resolution of geoip/geosite
// rule-sets at runtime. Set by libcore during initialization. Called by
// route/rule/rule_set_local.go when it encounters "geoip:xx" or "geosite:xx" paths.
package nekoutils

import "github.com/sagernet/sing-box/option"

var GetGeoIPHeadlessRules func(name string) ([]option.HeadlessRule, error)

var GetGeoSiteHeadlessRules func(name string) ([]option.HeadlessRule, error)
