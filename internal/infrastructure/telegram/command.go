package telegram

type Command struct {
	name        string
	description string
	cmdHandler  Handler
	textHandler Handler
	textNext    *Command // следующий шаг после ввода текста
	children    map[string]*Command
	bot         *Bot
	unhelp      bool // не показывать в списке команд
}

func (c *Command) subcommands() []*Command {
	var cmds []*Command
	for _, child := range c.children {
		cmds = append(cmds, child)
	}
	return cmds
}

func NewCommand(name string, description string, handler Handler) *Command {
	return &Command{
		name:        name,
		description: description,
		cmdHandler:  handler,
		children:    make(map[string]*Command),
	}
}

func (c *Command) ThenCommand(name string, description string, handler Handler) *Command {
	cmd := NewCommand(name, description, handler)
	cmd.bot = c.bot
	c.children[name] = cmd
	c.bot.addCommand(cmd)
	return cmd
}

func (c *Command) ThenText(handler Handler) *Command {
	stepName := c.name + ":text"
	step := &Command{
		name:     stepName,
		bot:      c.bot,
		children: make(map[string]*Command),
		unhelp:   true,
	}
	c.textHandler = handler
	c.textNext = step
	c.bot.commands[stepName] = step
	return step
}

func (c *Command) AddCommand(name string, description string, handler Handler) *Command {
	return c.bot.AddCommand(name, description, handler)
}
