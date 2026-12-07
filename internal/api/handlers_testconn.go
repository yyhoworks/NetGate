package api

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/integration/notify"
)

func (s *Server) handleTestCloudflare(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if s.cf == nil || !s.cf.Configured() {
		writeErr(w, http.StatusBadRequest, "尚未配置 Cloudflare API Token，请先输入并保存")
		return
	}
	zoneID, err := s.cf.VerifyZone(r.Context(), cfg.ZoneName)
	if err != nil {
		_ = s.store.AppendLog("DDNS", "bad", fmt.Sprintf("Cloudflare 连通性测试失败（%s）：%v", cfg.ZoneName, err), int(time.Since(start).Milliseconds()), s.now())
		writeErr(w, http.StatusBadGateway, "Cloudflare 校验失败："+err.Error())
		return
	}
	msg := fmt.Sprintf("Cloudflare 连通成功：已匹配域名 %s（Zone ID 前 8 位 %s…）", cfg.ZoneName, zoneID[:min(8, len(zoneID))])
	_ = s.store.AppendLog("DDNS", "ok", msg, int(time.Since(start).Milliseconds()), s.now())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "dryRun": false})
}

func (s *Server) handleTestTelegram(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	botTok := ""
	if s.secrets != nil {
		botTok = s.secrets.Get("TG_BOT_TOKEN")
	}
	if botTok == "" {
		botTok = os.Getenv("TG_BOT_TOKEN")
	}
	chatID := strings.TrimSpace(cfg.TelegramChatID)
	if chatID == "" && s.secrets != nil {
		chatID = s.secrets.Get("TG_CHAT_ID")
	}
	if botTok == "" || chatID == "" {
		writeErr(w, http.StatusBadRequest, "请先保存 Telegram Bot Token 与 Chat ID")
		return
	}
	text := fmt.Sprintf("[NetGate] 通知渠道测试成功（主域名 %s，时间 %s）", cfg.ZoneName, s.now().Format("15:04:05"))
	err = notify.SendTelegram(r.Context(), notify.TelegramConfig{
		BotToken: botTok,
		ChatID:   chatID,
		ProxyURL: cfg.TelegramProxyURL,
	}, text)
	if err != nil {
		_ = s.store.AppendLog("SYS", "bad", "Telegram 测试发送失败："+err.Error(), int(time.Since(start).Milliseconds()), s.now())
		writeErr(w, http.StatusBadGateway, "Telegram 发送失败："+err.Error())
		return
	}
	msg := "Telegram 测试消息已发送，请检查聊天窗口"
	_ = s.store.AppendLog("SYS", "ok", msg, int(time.Since(start).Milliseconds()), s.now())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "dryRun": false})
}

func (s *Server) handleClearDemo(w http.ResponseWriter, _ *http.Request) {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	start := time.Now()
	backupID := ""
	if s.backups != nil {
		if snap, err := s.backups.Create("pre-clear-rules"); err == nil {
			backupID = snap.ID
		}
	}
	if err := s.store.ClearAllProxyAndTunnelRules(); err != nil {
		writeErr(w, http.StatusInternalServerError, "清空规则失败："+err.Error())
		return
	}
	if s.caddy != nil {
		if _, err := s.caddy.Apply(nil, now); err != nil {
			writeErr(w, http.StatusInternalServerError, "已清空数据库，但更新 Caddyfile 失败："+err.Error())
			return
		}
	}
	msg := "已清空全部反代与打洞规则（已自动备份快照 " + backupID + "）"
	_ = s.store.AppendLog("SYS", "info", msg, int(time.Since(start).Milliseconds()), now)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "dryRun": false})
}
