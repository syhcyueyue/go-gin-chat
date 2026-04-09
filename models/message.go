package models

import (
	"fmt"
	"gorm.io/gorm"
	"sort"
	"strconv"
	"time"
)

type Message struct {
	ID         uint `gorm:"primarykey"`
	UserId     int
	ToUserId   int
	RoomId     int
	Content    string
	ImageUrl   string
	IsRecalled int       `gorm:"default:0"` // 0:未撤回 1:已撤回
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

func SaveContent(value interface{}) Message {
	var m Message
	m.UserId = value.(map[string]interface{})["user_id"].(int)
	m.ToUserId = value.(map[string]interface{})["to_user_id"].(int)
	m.Content = value.(map[string]interface{})["content"].(string)

	roomIdStr := value.(map[string]interface{})["room_id"].(string)

	roomIdInt, _ := strconv.Atoi(roomIdStr)

	m.RoomId = roomIdInt

	if _, ok := value.(map[string]interface{})["image_url"]; ok {
		m.ImageUrl = value.(map[string]interface{})["image_url"].(string)
	}

	ChatDB.Create(&m)
	return m
}

func GetLimitMsg(roomId string,offset int) []map[string]interface{} {

	var results []map[string]interface{}
	ChatDB.Model(&Message{}).
		Select("messages.*, users.username ,users.avatar_id").
		Joins("INNER Join users on users.id = messages.user_id").
		Where("messages.room_id = " + roomId).
		Where("messages.to_user_id = 0").
		Order("messages.id desc").
		Offset(offset).
		Limit(100).
		Scan(&results)

	if offset == 0{
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}

func GetLimitPrivateMsg(uid, toUId string,offset int) []map[string]interface{} {

	var results []map[string]interface{}
	ChatDB.Model(&Message{}).
		Select("messages.*, users.username ,users.avatar_id").
		Joins("INNER Join users on users.id = messages.user_id").
		Where("(" +
			"(" + "messages.user_id = " + uid + " and messages.to_user_id=" + toUId + ")" +
			" or " +
			"(" + "messages.user_id = " + toUId + " and messages.to_user_id=" + uid + ")" +
			")").
		Order("messages.id desc").
		Offset(offset).
		Limit(100).
		Scan(&results)

	if offset == 0{
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}

// RecallMessage 撤回消息
func RecallMessage(msgId int, userId int) error {
	var msg Message
	result := ChatDB.First(&msg, msgId)
	if result.Error != nil {
		return result.Error
	}
	
	// 检查是否是消息发送者
	if msg.UserId != userId {
		return fmt.Errorf("无权撤回他人消息")
	}
	
	// 检查消息是否在2分钟内
	if time.Since(msg.CreatedAt) > 2*time.Minute {
		return fmt.Errorf("消息超过2分钟，无法撤回")
	}
	
	// 检查消息是否已被撤回
	if msg.IsRecalled == 1 {
		return fmt.Errorf("消息已被撤回")
	}
	
	// 更新消息状态为已撤回
	msg.IsRecalled = 1
	msg.Content = "消息已撤回"
	result = ChatDB.Save(&msg)
	return result.Error
}

// GetMessageById 根据ID获取消息
func GetMessageById(msgId int) (Message, error) {
	var msg Message
	result := ChatDB.First(&msg, msgId)
	return msg, result.Error
}
