//go:build experimental

package engine

// Register experimental providers except AV-LEAGUE, now enabled by default.

import (
	_ "github.com/metatube-community/metatube-sdk-go/provider/avbase"
	_ "github.com/metatube-community/metatube-sdk-go/provider/madouqu"
	_ "github.com/metatube-community/metatube-sdk-go/provider/theporndb"
)
