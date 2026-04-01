package commands

import (
	"context"
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// tagsCommand handles /tags — list, add, delete, or set tags on tasks.
//
// Format:
//
//	/tags                           — list all tags
//	/tags add <name>                — create a tag
//	/tags del <name>                — delete a tag
//	/tags set <position> #tag1 #tag2 — add tags to an existing task
type tagsCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
	tags   services.TagService
}

// NewTagsCommand creates the /tags command handler.
func NewTagsCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService, tags services.TagService) Command {
	return &tagsCommand{sender: sender, users: users, tasks: tasks, tags: tags}
}

func (c *tagsCommand) Name() string { return "tags" }

func (c *tagsCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID
	args := strings.Fields(msg.CommandArguments())

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	// No arguments: list all tags
	if len(args) == 0 {
		return c.listTags(ctx, chatID, user.ID)
	}

	// Parse subcommand
	subcommand := strings.ToLower(args[0])
	switch subcommand {
	case "add":
		if len(args) < 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Usage: /tags add <name>"))
		}
		return c.addTag(ctx, chatID, user.ID, args[1])
	case "del":
		if len(args) < 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Usage: /tags del <name>"))
		}
		return c.delTag(ctx, chatID, user.ID, args[1])
	case "set":
		if len(args) < 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Usage: /tags set <position> #tag1 #tag2"))
		}
		return c.setTaskTags(ctx, chatID, user.ID, args[1:])
	default:
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Unknown subcommand. Try: list, add, del, or set"))
	}
}

func (c *tagsCommand) listTags(ctx context.Context, chatID int64, userID int64) error {
	userTags, err := c.tags.GetUserTags(ctx, userID)
	if err != nil {
		return err
	}

	if len(userTags) == 0 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "📋 No tags yet. Create one with: /tags add <name>"))
	}

	// Get task counts per tag
	counts, err := c.tags.CountTasksByTag(ctx, userID)
	if err != nil {
		return err
	}

	lines := []string{"📋 *Your Tags*:"}
	for _, tag := range userTags {
		count := counts[tag.Name]
		// In MarkdownV2, parentheses must be escaped
		lines = append(lines, fmt.Sprintf("• `%s` — %d pending tasks", escapeMD(tag.Name), count))
	}

	msg := tgbotapi.NewMessage(chatID, strings.Join(lines, "\n"))
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, msg)
}

func (c *tagsCommand) addTag(ctx context.Context, chatID int64, userID int64, name string) error {
	// Normalize to lowercase
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Tag name cannot be empty"))
	}

	// Create the tag (or return existing if already exists)
	tag, err := c.tags.CreateTag(ctx, userID, name)
	if err != nil {
		return err
	}

	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Tag `%s` created", escapeMD(tag.Name)))
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, msg)
}

func (c *tagsCommand) delTag(ctx context.Context, chatID int64, userID int64, name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Tag name cannot be empty"))
	}

	if err := c.tags.DeleteTag(ctx, userID, name); err != nil {
		return err
	}

	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Tag `%s` deleted", escapeMD(name)))
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, msg)
}

func (c *tagsCommand) setTaskTags(ctx context.Context, chatID int64, userID int64, args []string) error {
	if len(args) < 2 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Usage: /tags set <position> #tag1 #tag2"))
	}

	// First argument is the position (1-indexed)
	posStr := args[0]
	taskID, err := resolveTaskID(ctx, c.tasks, userID, posStr)
	if err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ %v", err)))
	}

	// Remaining arguments are tags (must start with #)
	var tagNames []string
	for _, arg := range args[1:] {
		if strings.HasPrefix(arg, "#") {
			tagName := strings.TrimPrefix(arg, "#")
			if tagName != "" {
				tagNames = append(tagNames, strings.ToLower(tagName))
			}
		}
	}

	if len(tagNames) == 0 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ No tags provided. Use: /tags set <pos> #tag1 #tag2"))
	}

	if err := c.tags.SetTagsOnTask(ctx, userID, taskID, tagNames); err != nil {
		return fmt.Errorf("set tags: %w", err)
	}

	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Added %d tag(s) to task", len(tagNames)))
	return c.sender.Send(ctx, msg)
}
