package models

import "time"

type Dates struct {
	LastConnectionAt          time.Time   `json:"lastConnectionAt"`
	LastNotificationsCheckAt  time.Time   `json:"lastNotificationsCheckAt"`
	LastCountryMessageCheckAt time.Time   `json:"lastCountryMessageCheckAt"`
	LastGlobalMessageCheckAt  time.Time   `json:"lastGlobalMessageCheckAt"`
	LastEventsCheckAt         time.Time   `json:"lastEventsCheckAt"`
	LastWorkOfferApplications []time.Time `json:"lastWorkOfferApplications"`
	LastHiresAt               []time.Time `json:"lastHiresAt"`
	LastWorkAt                time.Time   `json:"lastWorkAt"`
	LastCompanyJoinedAt       time.Time   `json:"lastCompanyJoinedAt"`
	LastDailyRewardClaimedAt  time.Time   `json:"lastDailyRewardClaimedAt"`
	LastHelpAskedAt           time.Time   `json:"lastHelpAskedAt"`
}

type Infos struct {
	IsPremium          bool   `json:"isPremium"`
	PremiumMonthsCount int    `json:"premiumMonthsCount"`
	ColorScheme        string `json:"colorScheme"`
	Font               string `json:"font"`
}

type Leveling struct {
	Level                int `json:"level"`
	TotalXp              int `json:"totalXp"`
	DailyXpLeft          int `json:"dailyXpLeft"`
	AvailableSkillPoints int `json:"availableSkillPoints"`
	SpentSkillPoints     int `json:"spentSkillPoints"`
	TotalSkillPoints     int `json:"totalSkillPoints"`
	FreeReset            int `json:"freeReset"`
}

type Energy struct {
	Level             int         `json:"level"`
	CurrentBarValue   int         `json:"currentBarValue"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	HourlyBarRegen    int         `json:"hourlyBarRegen"`
	Overflow          interface{} `json:"overflow"`
}

type Health struct {
	Level             int         `json:"level"`
	CurrentBarValue   float64     `json:"currentBarValue"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	HourlyBarRegen    int         `json:"hourlyBarRegen"`
	Overflow          interface{} `json:"overflow"`
}

type Hunger struct {
	Level             int         `json:"level"`
	CurrentBarValue   float64     `json:"currentBarValue"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	HourlyBarRegen    float64     `json:"hourlyBarRegen"`
	Overflow          interface{} `json:"overflow"`
}

type Attack struct {
	Level               int         `json:"level"`
	AmmoPercent         int         `json:"ammoPercent"`
	BuffsPercent        int         `json:"buffsPercent"`
	DebuffsPercent      int         `json:"debuffsPercent"`
	MilitaryRankPercent float64     `json:"militaryRankPercent"`
	Value               int         `json:"value"`
	Weapon              int         `json:"weapon"`
	Equipment           interface{} `json:"equipment"`
	Limited             interface{} `json:"limited"`
	Total               int         `json:"total"`
	TotalAfterSoftCap   interface{} `json:"totalAfterSoftCap"`
	Overflow            interface{} `json:"overflow"`
}

type Companies struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Entrepreneurship struct {
	Level             int         `json:"level"`
	CurrentBarValue   float64     `json:"currentBarValue"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	HourlyBarRegen    float64     `json:"hourlyBarRegen"`
	Overflow          interface{} `json:"overflow"`
}

type Production struct {
	Level             int         `json:"level"`
	CurrentBarValue   int         `json:"currentBarValue"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	HourlyBarRegen    float64     `json:"hourlyBarRegen"`
	Overflow          interface{} `json:"overflow"`
}

type CriticalChance struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            int         `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type CriticalDamages struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Armor struct {
	Level             int         `json:"level"`
	Value             interface{} `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         int         `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap float64     `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Precision struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         int         `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Dodge struct {
	Level             int         `json:"level"`
	Value             interface{} `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}
type LootChance struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Management struct {
	Level             int         `json:"level"`
	Value             int         `json:"value"`
	Weapon            interface{} `json:"weapon"`
	Equipment         interface{} `json:"equipment"`
	Limited           interface{} `json:"limited"`
	Total             int         `json:"total"`
	TotalAfterSoftCap interface{} `json:"totalAfterSoftCap"`
	Overflow          interface{} `json:"overflow"`
}

type Skills struct {
	Energy           Energy           `json:"energy"`
	Health           Health           `json:"health"`
	Hunger           Hunger           `json:"hunger"`
	Attack           Attack           `json:"attack"`
	Companies        Companies        `json:"companies"`
	Entrepreneurship Entrepreneurship `json:"entrepreneurship"`
	Production       Production       `json:"production"`
	CriticalChance   CriticalChance   `json:"criticalChance"`
	CriticalDamages  CriticalDamages  `json:"criticalDamages"`
	Armor            Armor            `json:"armor"`
	Precision        Precision        `json:"precision"`
	Dodge            Dodge            `json:"dodge"`
	LootChance       LootChance       `json:"lootChance"`
	Management       Management       `json:"management"`
}

type Stats struct {
	DamagesCount int `json:"damagesCount"`
}

type UserDamages struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type WeeklyUserDamages struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserWealth struct {
	Value float64 `json:"value"`
	Rank  int     `json:"rank"`
	Tier  string  `json:"tier"`
}

type UserLevel struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserReferrals struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserTerrain struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserPremiumMonths struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserCasesOpened struct {
	Value int    `json:"value"`
	Rank  int    `json:"rank"`
	Tier  string `json:"tier"`
}

type UserBounty struct {
	Value float64 `json:"value"`
	Rank  int     `json:"rank"`
	Tier  string  `json:"tier"`
}

type Rankings struct {
	UserDamages       UserDamages       `json:"userDamages"`
	WeeklyUserDamages WeeklyUserDamages `json:"weeklyUserDamages"`
	UserWealth        UserWealth        `json:"userWealth"`
	UserLevel         UserLevel         `json:"userLevel"`
	UserReferrals     UserReferrals     `json:"userReferrals"`
	UserTerrain       UserTerrain       `json:"userTerrain"`
	UserPremiumMonths UserPremiumMonths `json:"userPremiumMonths"`
	UserCasesOpened   UserCasesOpened   `json:"userCasesOpened"`
	UserBounty        UserBounty        `json:"userBounty"`
}

type UserResponse struct {
	Result struct {
		Data struct {
			Dates        Dates     `json:"dates"`
			Infos        Infos     `json:"infos"`
			Leveling     Leveling  `json:"leveling"`
			ID           string    `json:"_id"`
			Username     string    `json:"username"`
			Country      string    `json:"country"`
			IsActive     bool      `json:"isActive"`
			Skills       Skills    `json:"skills"`
			MilitaryRank int       `json:"militaryRank"`
			CreatedAt    time.Time `json:"createdAt"`
			Stats        Stats     `json:"stats"`
			Rankings     Rankings  `json:"rankings"`
			AvatarURL    string    `json:"avatarUrl"`
			Mu           string    `json:"mu"`
		} `json:"data"`
	} `json:"result"`
}
