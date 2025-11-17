package tools

// import (
// 	"encoding/json"
// 	"fmt"
// )

// func HandleEmailMessage(userService *UserServiceImpl, msg string) {
// 	var task tools.EmailTask
// 	if err := json.Unmarshal([]byte(msg), &task); err != nil {
// 		fmt.Println("Invalid message:", err)
// 		return
// 	}
// 	fmt.Println(task)
// 	user, err := userService.GetUserWithoutContext(task.Payload.UserId)
// 	if err != nil {
// 		return
// 	}
// 	if err := tools.SendEmail(task, user); err != nil {
// 		fmt.Println("Failed to send email:", err)
// 	} else {
// 		fmt.Println("Email sent to:", user.Email)
// 	}
// }
