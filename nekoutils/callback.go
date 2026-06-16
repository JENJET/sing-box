// NekoBox modification: callback notified when the user switches proxy via
// external API (Clash Dashboard). Allows the Android UI to stay in sync.
package nekoutils

var Selector_OnProxySelected func(selectorTag string, tag string)
