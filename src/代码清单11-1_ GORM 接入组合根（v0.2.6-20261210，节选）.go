import (
	"fmt"
	"log"
	"log/slog"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"lab-management-system-go/internal/config"
	"lab-management-system-go/internal/impl/auth"
	"lab-management-system-go/internal/impl/harness"
	"lab-management-system-go/internal/impl/saas"
	"lab-management-system-go/internal/impl/service"
	"lab-management-system-go/internal/server"
)

func main() {
	port, err := config.Port()
	if err != nil {
		log.Fatalf("装配失败: %v", err)
	}
	dsn, err := config.DatabaseURL()
	if err != nil {
		log.Fatalf("装配失败: %v", err)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("装配失败: 数据库连接不可用: %v", err)
	}