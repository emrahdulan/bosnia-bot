package commands

import (
	"bot/warera/configs"
	"bot/warera/models"
	"bot/warera/utils"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
)

type User struct {
	User     string `json:"user"`
	Level    int    `json:"level"`
	Skill    string `json:"skill"`
	War      int    `json:"war_skill"`
	Eco      int    `json:"eco_skill"`
	Dmg      int    `json:"dmg"`
	IsActive string `json:"is_active"`
	Mu       string `json:"mu"`
}

func SortUsersByDmg(users []User) {
	sort.Slice(users, func(i, j int) bool {
		return users[i].Dmg > users[j].Dmg // highest dmg first
	})
}

func CheckEnemiesBuild(client *http.Client, config *configs.Config) string {
	ctx := context.Background()

	mu, err := GetMuByID(ctx, client, config)
	if err != nil {
		return "mu failed successfully"
	}

	var users []models.UserResponse
	errors := 0

	for _, userId := range mu.Result.Data.Members {
		user, err := GetUserLite(ctx, client, config, userId)
		if err != nil {
			errors++
			log.Println(err.Error())
			continue
		}
		users = append(users, *user)
	}

	if errors >= 25 {
		return "users failed successfully"

	}

	eco := 0
	war := 0

	enemies := []User{}

	for _, user := range users {
		ecoSkillSum := 0
		warSkillSum := 0

		ecoSkillSum += user.Result.Data.Skills.Energy.Level
		ecoSkillSum += user.Result.Data.Skills.Companies.Level
		ecoSkillSum += user.Result.Data.Skills.Entrepreneurship.Level
		ecoSkillSum += user.Result.Data.Skills.Production.Level
		ecoSkillSum += user.Result.Data.Skills.Management.Level

		warSkillSum += user.Result.Data.Skills.Health.Level
		warSkillSum += user.Result.Data.Skills.Hunger.Level
		warSkillSum += user.Result.Data.Skills.Attack.Level
		warSkillSum += user.Result.Data.Skills.CriticalChance.Level
		warSkillSum += user.Result.Data.Skills.CriticalDamages.Level
		warSkillSum += user.Result.Data.Skills.Armor.Level
		warSkillSum += user.Result.Data.Skills.Precision.Level
		warSkillSum += user.Result.Data.Skills.Dodge.Level
		warSkillSum += user.Result.Data.Skills.LootChance.Level
		warSkillSum += user.Result.Data.Skills.Management.Level

		if ecoSkillSum >= warSkillSum {
			eco++
		} else {
			war++
		}

		enemies = append(enemies, User{
			User:  user.Result.Data.Username,
			Level: user.Result.Data.Leveling.Level,
			War:   warSkillSum,
			Eco:   ecoSkillSum,
			Dmg:   user.Result.Data.Stats.DamagesCount,
		})
	}

	msg := fmt.Sprintf(
		"neprijatelj u brojkama\n\teco mode: %d\n\twar mode: %d\n\terr mode: %d\nIgraci:\n",
		eco,
		war,
		errors,
	)

	SortUsersByDmg(enemies)

	for _, enemy := range enemies {
		msg += fmt.Sprintf(
			"\t%d  \t%s \t\tEcoLvl: %d \tWarLvl: %d \tDmg: %d\n",
			enemy.Level,
			enemy.User,
			enemy.Eco,
			enemy.War,
			enemy.Dmg,
		)
	}

	return msg
}

func CheckCountryBuild(client *http.Client, config *configs.Config) string {
	ctx := context.Background()

	mu, err := GetUsersByCountry(ctx, client, config)
	if err != nil {
		return "mu failed successfully"
	}

	var users []models.UserResponse
	errors := 0

	for _, item := range mu.Result.Data.Items {
		user, err := GetUserLite(ctx, client, config, item.ID)
		if err != nil {
			errors++
			log.Println(err.Error())
			continue
		}
		users = append(users, *user)
	}

	if errors >= 25 {
		return "country users failed successfully"

	}

	eco := 0
	war := 0

	glasaci := 0
	bebe := 0
	neaktivni := 0

	users_res := []User{}

	for _, user := range users {
		ecoSkillSum := 0
		warSkillSum := 0
		skill := ""

		ecoSkillSum += user.Result.Data.Skills.Energy.Level
		ecoSkillSum += user.Result.Data.Skills.Companies.Level
		ecoSkillSum += user.Result.Data.Skills.Entrepreneurship.Level
		ecoSkillSum += user.Result.Data.Skills.Production.Level
		ecoSkillSum += user.Result.Data.Skills.Management.Level

		warSkillSum += user.Result.Data.Skills.Health.Level
		warSkillSum += user.Result.Data.Skills.Hunger.Level
		warSkillSum += user.Result.Data.Skills.Attack.Level
		warSkillSum += user.Result.Data.Skills.CriticalChance.Level
		warSkillSum += user.Result.Data.Skills.CriticalDamages.Level
		warSkillSum += user.Result.Data.Skills.Armor.Level
		warSkillSum += user.Result.Data.Skills.Precision.Level
		warSkillSum += user.Result.Data.Skills.Dodge.Level
		warSkillSum += user.Result.Data.Skills.LootChance.Level
		warSkillSum += user.Result.Data.Skills.Management.Level

		if ecoSkillSum >= warSkillSum {
			eco++
			skill = "ECO"
		} else {
			war++
			skill = "WAR"
		}

		if user.Result.Data.Leveling.Level >= 10 {
			glasaci++
		} else {
			bebe++
		}

		if !user.Result.Data.IsActive {
			neaktivni++
		}

		aktivan := "NE"
		if user.Result.Data.IsActive {
			aktivan = "DA"
		}

		users_res = append(users_res, User{
			User:     user.Result.Data.Username,
			Level:    user.Result.Data.Leveling.Level,
			Skill:    skill,
			War:      warSkillSum,
			Eco:      ecoSkillSum,
			Dmg:      user.Result.Data.Stats.DamagesCount,
			Mu:       utils.ResolveMuName(user.Result.Data.Mu),
			IsActive: aktivan,
		})
	}

	msg := fmt.Sprintf(
		"Bosna u brojkama\n\tigraca s pravom glasa: %d\tbebaca: %d \tneaktivnih: %d\n\teco mode: %d\n\twar mode: %d\n\terr mode: %d\nIgraci:\n",
		glasaci,
		bebe,
		neaktivni,
		eco,
		war,
		errors,
	)

	//SortUsersByDmg(users_res)

	for _, user := range users_res {
		msg += fmt.Sprintf(
			"\t%d  \t%s \tActive: %s \tMode: %s \tDmg: %d \tMu: %s\n",
			user.Level,
			user.User,
			user.IsActive,
			user.Skill,
			user.Dmg,
			user.Mu,
		)
	}

	return msg
}

type GetUserLiteRequest struct {
	UserID string `json:"userId"`
}

func GetUserLite(ctx context.Context, client *http.Client, config *configs.Config, userID string) (*models.UserResponse, error) {
	url := "https://api2.warera.io/trpc/user.getUserLite"

	reqBody := GetUserLiteRequest{
		UserID: userID,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", config.ApiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var userResp models.UserResponse
	if err := json.Unmarshal(body, &userResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &userResp, nil
}

type GetMuRequest struct {
	MuId string `json:"muId"`
}

func GetMuByID(ctx context.Context, client *http.Client, config *configs.Config) (*models.MuResponse, error) {
	url := "https://api2.warera.io/trpc/mu.getById"

	reqBody := GetMuRequest{
		MuId: config.MuId,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", config.ApiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var muResp models.MuResponse
	if err := json.Unmarshal(body, &muResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &muResp, nil
}

type GetUsersByCountryRequest struct {
	CountryId string  `json:"countryId"`
	Limit     int     `json:"limit"`
	Cursor    *string `json:"cursor,omitempty"`
}

func GetUsersByCountry(ctx context.Context, client *http.Client, config *configs.Config) (*models.UsersByCountryResponse, error) {
	url := "https://api2.warera.io/trpc/user.getUsersByCountry"

	reqBody := GetUsersByCountryRequest{
		CountryId: config.CountryId,
		Limit:     100,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", config.ApiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var usersResp models.UsersByCountryResponse
	if err := json.Unmarshal(body, &usersResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &usersResp, nil
}
