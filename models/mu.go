package models

import "time"

type Roles struct {
	Managers   []string `json:"managers"`
	Commanders []string `json:"commanders"`
}

type MuLeveling struct {
	Level          int `json:"level"`
	MonthlyDamages int `json:"monthlyDamages"`
}

type ActiveUpgradeLevels struct {
	Dormitories int `json:"dormitories"`
}

type InvestedMoneyByUsers struct {
	Six975Ee57F064196115F238Ea int `json:"6975ee57f064196115f238ea"`
	Six994566Aa3B316Eea22A3De7 int `json:"6994566aa3b316eea22a3de7"`
	Six98B5E82Caf3B63B5F1Ae8C7 int `json:"698b5e82caf3b63b5f1ae8c7"`
}

type MuWeeklyDamages struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type MuBounty struct {
	Value float64 `json:"value"`
	Rank  int     `json:"rank"`
	Tier  string  `json:"tier"`
}

type MuDamages struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type MuTerrain struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type MuWealth struct {
	Value float64 `json:"value"`
	Rank  int     `json:"rank"`
	Tier  string  `json:"tier"`
}

type MuRankings struct {
	MuWeeklyDamages MuWeeklyDamages `json:"muWeeklyDamages"`
	MuBounty        MuBounty        `json:"muBounty"`
	MuDamages       MuDamages       `json:"muDamages"`
	MuTerrain       MuTerrain       `json:"muTerrain"`
	MuWealth        MuWealth        `json:"muWealth"`
}

type MuResponse struct {
	Result struct {
		Data struct {
			Roles                Roles                `json:"roles"`
			Leveling             MuLeveling           `json:"leveling"`
			MercenaryReputation  int                  `json:"mercenaryReputation"`
			ID                   string               `json:"_id"`
			User                 string               `json:"user"`
			Region               string               `json:"region"`
			Name                 string               `json:"name"`
			Members              []string             `json:"members"`
			CreatedAt            time.Time            `json:"createdAt"`
			UpdatedAt            time.Time            `json:"updatedAt"`
			V                    int                  `json:"__v"`
			ActiveUpgradeLevels  ActiveUpgradeLevels  `json:"activeUpgradeLevels"`
			AvatarURL            string               `json:"avatarUrl"`
			InvestedMoneyByUsers InvestedMoneyByUsers `json:"investedMoneyByUsers"`
			Rankings             MuRankings           `json:"rankings"`
		} `json:"data"`
	} `json:"result"`
}
