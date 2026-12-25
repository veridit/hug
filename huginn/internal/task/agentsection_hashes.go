package task

// ShippedSectionHashes are the SectionHash of every "## Tasks: hug" text hug
// has shipped, oldest first, today's last (found by building each release tag
// and hashing its agentSection). TestShippedSectionHashesEndWithToday fails when
// today's text is not the last: append its hash, never replace one, so the
// older texts stay known (4gzfyc).
var ShippedSectionHashes = []string{
	"efdbbf994fa8bde0f6069c3a30ad5aa5e7d8ee11248596c0be9fc00438ae089f",
	"b1aa329c31abf8a26eff2672dec1f318a0b769171c11cc85fdde582d87eca941",
	"ac80771368c8d20fc3756806b479dff8c2aef5e5b89ad82803715aea63532b75",
	"213a2e7aff85257be7bb1d97f7c5a8d8ff76bed7189d6d9cc469e86e8aba2235",
	"09c87174b0f99095d1f7c1b03d685a6f5fb2643980399abba2b644932eba2575",
	"4f719272a220c6c9ec01de8deebf14e59f924fffc097e5c4b262fcbe5dc5cbdb",
	"fb943a8e8a2e03659f75486a3223246b96ccf6d2827f8c647cce547d02da9b63",
	"d4636175d9a4bfec1bd3fd0c45dc407b8580587d5c9944b3b1cd682ca82d2399",
	"d7ada11c002aaa01af2603ac15ba8f565276d5ad6b162172c476abe68329a00b",
	"047e4eda0f1cc1d2903754f8b8095037dcdb39a3acbf3cf4862e5284fba3c91e",
	"4e0734193f1fb1675f5ca51802eca50f8cf71f84aaf51fab46f0162deba4abc9",
	"ed972fcd35a3ef17b66026ab70aa5e80ad83e50923ffb5f5fc3ac98e0bee8519",
	"adf2aeea9b57cd288e1fc3a65b3dd6205626e24b21aa482bc0a109de9d197aef",
	"797882a9346f565d59331a4ab9264bafecd4c86fb8da3856231baae051d36f5b",
	"9484aca248e3d10a68aa642b8ca15e201026cf10faeac75a2baf6c9f627304fa",
	"f4b1f367bc57371dfbd5df5e61d144eb78cdf6885e1855e8140a2988aac37ae5",
	"94838175427b98a1bca299ba78c170053b47f5e9adde655b017789b6875c6dce",
	"6e22111c0459eca7cebbe840ac39236d128cb0508c2b542632bac6b95d82572e",
}
