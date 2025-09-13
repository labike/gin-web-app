package mysql

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"gin-demo/models"
)

const secret = "jf0ifo9wrhruf9#F321G$#Y$%R!@R"

func CheckUserExists(username string) (err error) {
	sqlStr := `select count(user_id) from user where username=?`
	var count int
	if err := db.Get(&count, sqlStr, username); err != nil {
		return err
	}
	if count > 0 {
		return ErrorUserExists
	}
	return
}

func InsertUser(user *models.User) (err error) {
	// 密码加密
	password := encryptPassword(user.Password)
	// 执行sql入库
	sqlStr := `insert into user (user_id, username, password) values (?, ?, ?)`
	_, err = db.Exec(sqlStr, user.UserID, user.Username, password)
	if err != nil {
		return err
	}
	return nil
}

func encryptPassword(oPassword string) string {
	h := md5.New()
	h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum([]byte(oPassword)))
}

func Login(user *models.User) (err error) {
	oPassword := user.Password
	sqlStr := `select user_id, username, password from user where username=?`
	err = db.Get(user, sqlStr, user.Username)
	if err == sql.ErrNoRows {
		return ErrorUserNotExists
	}
	if err != nil {
		return err
	}
	password := encryptPassword(oPassword)
	// 判断密码是否正确
	if password != user.Password {
		return ErrorPasswordInvalid
	}
	return
}

func GetUserById(id int64) (user *models.User, err error) {
	user = new(models.User)
	sqlStr := `select user_id, username from user where user_id=?`
	err = db.Get(user, sqlStr, id)
	return
}
