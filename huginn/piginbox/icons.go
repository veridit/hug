package piginbox

// Icons is one Unicode symbol for each name in hug's member list
// (internal/names.List; TestEveryNameHasItsOwnIcon keeps the two equal and
// every symbol different) (r7pveh). The literal creature where Unicode has
// one, an evocative symbol where it has not. One code point each: no ZWJ
// sequence, no variation selector, no colour-only difference. The names stay
// the ids; an icon is only shown beside one.
var Icons = map[string]string{
	"owl": "🦉", "crab": "🦀", "badger": "🦡", "fox": "🦊", "cat": "🐱", "chipmunk": "🐿",
	"cricket": "🦗", "dove": "🕊", "eagle": "🦅", "fish": "🐟", "giraffe": "🦒",
	"ladybug": "🐞", "mosquito": "🦟", "shrimp": "🦐", "buffalo": "🐃", "butterfly": "🦋",
	"bear": "🐻", "deer": "🦌", "duck": "🦆", "frog": "🐸", "goat": "🐐", "lion": "🦁",
	"wolf": "🐺", "horse": "🐴", "koala": "🐨", "llama": "🦙", "mouse": "🐭", "otter": "🦦",
	"panda": "🐼", "peacock": "🦚", "penguin": "🐧", "shark": "🦈", "sheep": "🐑",
	"sloth": "🦥", "snail": "🐌", "snake": "🐍", "spider": "🕷", "squid": "🦑", "swan": "🦢",
	"whale": "🐳", "turtle": "🐢", "rabbit": "🐰", "parrot": "🦜", "jaguar": "🐆",
	"lizard": "🦎", "monkey": "🐒", "gorilla": "🦍", "camel": "🐪", "elephant": "🐘",
	"rhino": "🦏", "hippo": "🦛", "kangaroo": "🦘", "hedgehog": "🦔", "raccoon": "🦝",
	"flamingo": "🦩", "dolphin": "🐬", "octopus": "🐙", "zebra": "🦓", "guppy": "🐠",
	"nautilus": "🐚", "unicorn": "🦄", "dragon": "🐉", "griffin": "🏰", "phoenix": "🔥",
	"sphinx": "❓", "kraken": "🌊", "yeti": "🧊", "hydra": "🐲", "pegasus": "🪽",
	"minotaur": "🐂", "golem": "🗿", "robot": "🤖", "droid": "⚙", "wren": "🐤",
	"finch": "🐥", "heron": "🪿", "kite": "🪁", "robin": "🐣", "tern": "🪶", "raven": "🐦",
}

// Icon is name's symbol, "•" for a name not in the list (a person, a name a
// member chose itself).
func Icon(name string) string {
	if ic, ok := Icons[name]; ok {
		return ic
	}
	return "•"
}
