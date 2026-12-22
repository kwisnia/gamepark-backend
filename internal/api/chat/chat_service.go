package chat

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
)

func GetChatHistory(requestingUser uint, secondUser string, pageSize int, page int) ([]userschema.Message, error) {
	secondUserID, err := user.GetIDByUsername(secondUser)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	offset := pageSize * (page - 1)
	return GetMessagesBetweenUsers(pageSize, offset, requestingUser, secondUserID)
}

func GetUsersChatReceivers(userID uint) ([]user.BasicUserDetails, error) {
	uniqueUsers, err := GetUniqueUserChatHistory(userID)
	if err != nil {
		return nil, err
	}
	if len(uniqueUsers) == 0 {
		return []user.BasicUserDetails{}, nil
	}
	usersMap, err := user.GetBasicUserDetailsByIDs(uniqueUsers)
	if err != nil {
		return nil, err
	}
	users := make([]user.BasicUserDetails, 0, len(uniqueUsers))
	for _, uid := range uniqueUsers {
		if details, ok := usersMap[uid]; ok {
			users = append(users, details)
		}
	}
	return users, nil
}

func SaveNewMessage(creator uint, form MessageForm) (*userschema.Message, error) {
	msg := userschema.Message{
		SenderID:   creator,
		ReceiverID: form.Receiver,
		Content:    form.Content,
	}
	if err := CreateMessage(&msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func PrepareWebSocketMessage(sender uint, msg *userschema.Message) ([]byte, error) {
	userDetails := user.GetBasicUserDetailsByID(sender)
	if userDetails == nil {
		log.Println("User not found")
		return nil, fmt.Errorf("user not found")
	}
	receiverMessage := map[string]any{
		"sender":      userDetails,
		"content":     msg.Content,
		"message":     msg,
		"messageType": "chatMessage",
	}
	return json.Marshal(receiverMessage)
}
