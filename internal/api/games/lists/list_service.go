package lists

import (
	"errors"

	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements/dispatcher"
	"github.com/kwisnia/inzynierka-backend/internal/api/games"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"gorm.io/gorm"
)

type GameListDetails struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Games       []games.GameListElement `json:"games"`
}

func GetUserLists(userName string) ([]schema.GameList, error) {
	userID, err := user.GetIDByUsername(userName)
	if err != nil {
		return nil, errors.New("user not found")
	}
	lists, err := GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	return lists, nil
}

func GetListDetails(listID int) (*GameListDetails, error) {
	list, err := GetByID(uint(listID))
	if err != nil {
		return nil, err
	}
	listGames, err := GetGames(list)
	if err != nil {
		return nil, err
	}
	return &GameListDetails{
		Name:        list.Name,
		Description: list.Description,
		Games:       listGames,
	}, nil
}

func CreateList(owner uint, listDetails ListForm) error {
	list := schema.GameList{
		Name:        listDetails.Name,
		Description: listDetails.Description,
		Owner:       owner,
	}
	err := Save(&list)
	if err != nil {
		return err
	}
	go func() {
		userListCount, err := GetCountForUser(owner)
		if err != nil {
			return
		}
		dispatcher.DispatchAchievementCheck(owner, achievements.ConditionTypeLists, userListCount)
	}()
	return nil
}

func AddGameToList(listId int, gameSlug string, requestingUserID uint) error {
	list, err := GetByID(uint(listId))
	if err != nil {
		return err
	}
	if list.Owner != requestingUserID {
		return errors.New("you are not the owner of this list")
	}
	gameID, err := games.GetGameIDBySlug(gameSlug)
	if err != nil {
		return err
	}
	return AddGame(list, &schema.Game{Model: gorm.Model{ID: gameID}})
}

func DeleteList(listId int, requestingUserID uint) error {
	list, err := GetByID(uint(listId))
	if err != nil {
		return err
	}
	if list.Owner != requestingUserID {
		return errors.New("you are not the owner of this list")
	}
	return Delete(list)
}

func UpdateList(listId int, listDetails ListForm, requestingUserID uint) error {
	list, err := GetByID(uint(listId))
	if err != nil {
		return err
	}
	if list.Owner != requestingUserID {
		return errors.New("you are not the owner of this list")
	}
	list.Name = listDetails.Name
	list.Description = listDetails.Description
	return Update(list)
}

func DeleteGameFromList(listId int, gameSlug string, requestingUserID uint) error {
	list, err := GetByID(uint(listId))
	if err != nil {
		return err
	}
	if list.Owner != requestingUserID {
		return errors.New("you are not the owner of this list")
	}
	gameID, err := games.GetGameIDBySlug(gameSlug)
	if err != nil {
		return err
	}
	return RemoveGame(list, &schema.Game{Model: gorm.Model{ID: gameID}})
}

func CountByUser(userID uint) (int64, error) {
	count, err := GetCountForUser(userID)
	if err != nil {
		return 0, err
	}
	return count, nil
}
