//go:build experimental

package engine

// Register experimental providers. Actor search already imports AV-LEAGUE.

import (
	_ "github.com/metatube-community/metatube-sdk-go/provider/avbase"
	_ "github.com/metatube-community/metatube-sdk-go/provider/madouqu"
	_ "github.com/metatube-community/metatube-sdk-go/provider/theporndb"
)
