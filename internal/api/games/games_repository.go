package games

import (
	"strings"

	schema2 "github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GameListElement struct {
	gorm.Model `json:"-"`
	ID         uint          `json:"id"`
	Slug       string        `json:"slug"`
	Name       string        `json:"name"`
	Cover      schema2.Cover `gorm:"foreignKey:GameID" json:"cover,omitempty"`
}

var allowedGameSorts = map[string]string{
	"id.asc":                 "id ASC",
	"id.desc":                "id DESC",
	"aggregated_rating.asc":  "aggregated_rating ASC",
	"aggregated_rating.desc": "aggregated_rating DESC",
	"rating.asc":             "rating ASC",
	"rating.desc":            "rating DESC",
	"name.asc":               "name ASC",
	"name.desc":              "name DESC",
	"first_release_date.asc": "first_release_date ASC",
	"first_release_date.desc": "first_release_date DESC",
}

// ResolveGameOrder maps a client sort parameter to an allowlisted SQL ORDER BY expression.
func ResolveGameOrder(sort string) string {
	if order, ok := allowedGameSorts[strings.ToLower(strings.TrimSpace(sort))]; ok {
		return order
	}
	return "id ASC"
}

func GetPage(pageSize int, offset int, filters []int, sort string, search string) ([]GameListElement, error) {
	var games []GameListElement
	order := ResolveGameOrder(sort)
	query := database.DB.Preload("Cover").Model(&schema2.Game{}).
		Order(order)
	if strings.HasPrefix(order, "rating ") {
		query = query.Order("rating_count DESC")
	} else {
		query = query.Order("aggregated_rating_count DESC")
	}
	query = query.Order("id ASC").Limit(pageSize).Offset(offset)
	if len(filters) > 0 {
		query = query.Where("category_id IN ?", filters)
	}
	if trimmedSearch := strings.TrimSpace(search); trimmedSearch != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(trimmedSearch)+"%")
	}
	if err := query.Find(&games).Error; err != nil {
		return nil, err
	}
	return games, nil
}

func GetSimilarGames(id uint) ([]schema2.GameSimilarGame, error) {
	var similarGames []schema2.GameSimilarGame
	if err := database.DB.Raw(
		"SELECT game_id, similar_game_id FROM game_similar_games WHERE game_id = ? UNION ALL SELECT game_id, similar_game_id FROM game_similar_games WHERE similar_game_id = ?",
		id, id,
	).Scan(&similarGames).Error; err != nil {
		return nil, err
	}
	return similarGames, nil
}

func GetGameBySlug(slug string) (schema2.Game, error) {
	game := schema2.Game{}
	if err := database.DB.
		Preload("InvolvedCompanies.Company").
		Preload("Artworks").
		Preload("Videos").
		Preload("Screenshots").
		Preload("Cover").
		Preload("Genres").
		Preload("Platforms").
		Where("slug = ?", slug).First(&game).Error; err != nil {
		return game, err
	}
	return game, nil
}

func GetGameIDBySlug(slug string) (uint, error) {
	var game struct {
		ID uint
	}
	if err := database.DB.Model(&schema2.Game{}).Select("id").Where("slug = ?", slug).Take(&game).Error; err != nil {
		return 0, err
	}
	return game.ID, nil
}

func GetGameById(id uint) (schema2.Game, error) {
	game := schema2.Game{}
	if err := database.DB.Where("id = ?", id).First(&game).Error; err != nil {
		return game, err
	}
	return game, nil
}

func GetGameShortInfoBySlug(slug string) (GameListElement, error) {
	game := GameListElement{}
	if err := database.DB.Model(&schema2.Game{}).Preload("Cover").Where("slug = ?", slug).First(&game).Error; err != nil {
		return game, err
	}
	return game, nil
}

func GetGameShortInfosByIds(ids []uint) ([]GameListElement, error) {
	if len(ids) == 0 {
		return []GameListElement{}, nil
	}
	var games []GameListElement
	if err := database.DB.Model(&schema2.Game{}).Preload("Cover").Where("id IN ?", ids).Find(&games).Error; err != nil {
		return nil, err
	}
	return games, nil
}

func GetGameShortInfosBySlugs(slugs []string) (map[string]GameListElement, error) {
	result := make(map[string]GameListElement, len(slugs))
	if len(slugs) == 0 {
		return result, nil
	}
	var games []GameListElement
	if err := database.DB.Model(&schema2.Game{}).Preload("Cover").Where("slug IN ?", slugs).Find(&games).Error; err != nil {
		return nil, err
	}
	for _, g := range games {
		result[g.Slug] = g
	}
	return result, nil
}

func CreateGame(game *schema2.Game) error {
	return database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&game).Error
}

func UpdateGame(game *schema2.Game) error {
	return database.DB.Session(&gorm.Session{FullSaveAssociations: true}).Save(game).Error
}

func DeleteGame(id uint) error {
	return database.DB.Delete(&schema2.Game{}, id).Error
}

func GetExternalCategories() ([]schema2.ExternalCategory, error) {
	var categories []schema2.ExternalCategory
	if err := database.DB.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}
