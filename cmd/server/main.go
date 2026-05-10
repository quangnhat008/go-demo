package main // Mọi file Go bắt đầu bằng tên package. Package main là điểm chạy của chương trình.

import (
	"fmt"
	"go-learning/internal"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	internal.LoadConfig()

	// 1. Thiết lập nơi lưu log (Lumberjack để xoay vòng file)
	fileLogger := &lumberjack.Logger{
		Filename:   internal.Env.LogFilename,
		MaxSize:    internal.Env.LogMaxSize,
		MaxBackups: 3,    // Giữ lại tối đa 3 file cũ
		MaxAge:     28,   // Xóa sau 28 ngày
		Compress:   true, // Nén file cũ thành .gz để tiết kiệm ổ cứng
	}

	consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout}
	multi := zerolog.MultiLevelWriter(consoleWriter, fileLogger)
	log.Logger = zerolog.New(multi).With().Timestamp().Logger()

	port := internal.Env.Port
	srv := &http.Server{
		Addr:           port,
		Handler:        internal.SetupRouter(),
		ReadTimeout:    internal.Env.ServerReadTimeout,
		WriteTimeout:   internal.Env.WriteTimeout,
		IdleTimeout:    120 * time.Second, // Tối ưu việc tái sử dụng kết nối (Keep-alive)
		MaxHeaderBytes: 1 << 20,           // Giới hạn 1MB để tránh tấn công DoS qua Header
	}

	// In log thông báo trước
	fmt.Println("✅ Server running on port", port)

	// Bắt đầu lắng nghe
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("Server failed to start")
	}
}
