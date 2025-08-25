package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Character struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Shikai  string `json:"shikai"`
	Bankai  string `json:"bankai"`
	Ability string `json:"ability"`
	Image   string `json:"image"`
}

// JSONファイルを読み込む関数
func loadCharacters() ([]Character, error) {
	data, err := os.ReadFile("data/characters.json")
	if err != nil {
		return nil, err
	}
	var characters []Character
	err = json.Unmarshal(data, &characters)
	if err != nil {
		return nil, err
	}
	return characters, nil
}

func main() {
	r := gin.Default()

	// CORS対応（開発用）
	r.Use(cors.Default()) // すべてのオリジンを許可

	// キャラ一覧取得
	r.GET("/characters", func(c *gin.Context) {
		chars, err := loadCharacters()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "データ読み込みエラー"})
			return
		}
		c.JSON(http.StatusOK, chars)
	})

	// 特定キャラ取得（例: /characters/1）
	r.GET("/characters/:id", func(c *gin.Context) {
		chars, err := loadCharacters()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "データ読み込みエラー"})
			return
		}

		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "IDは数字で指定してください"})
			return
		}

		for _, char := range chars {
			if char.ID == id {
				c.JSON(http.StatusOK, char)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "キャラが見つかりません"})
	})

	// サーバー起動
	// http://localhost:8080
	r.Run(":8080")
}