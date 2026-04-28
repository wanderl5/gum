// Package spin provides a shell script interface for the spinner bubble.
// https://github.com/charmbracelet/bubbles/tree/master/spinner
//
// It is useful for displaying that some task is running in the background
// while consuming it's output so that it is not shown to the user.
//
// For example, let's do a long running task: $ sleep 5
//
// We can simply prepend a spinner to this task to show it to the user, while
// performing the task / command in the background.
//
// $ gum spin -t "Taking a nap..." -- sleep 5
//
// The spinner will automatically exit when the task is complete.
package spin

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"syscall"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
	"github.com/charmbracelet/x/xpty"
)

type spinState struct {
	executing *exec.Cmd
	bothbuf   bytes.Buffer
	outbuf    bytes.Buffer
	errbuf    bytes.Buffer
}

type model struct {
	spinner    spinner.Model
	title      string
	padding    []int
	align      string
	command    []string
	quitting   bool
	isTTY      bool
	status     int
	stdout     string
	stderr     string
	output     string
	showStdout bool
	showStderr bool
	showError  bool
	err        error
	state      *spinState
}

type errorMsg error

type finishCommandMsg struct {
	stdout string
	stderr string
	output string
	status int
}

func commandStart(m *model) tea.Cmd {
	return func() tea.Msg {
		var args []string
		if len(m.command) > 1 {
			args = m.command[1:]
		}

		m.state.executing = exec.CommandContext(context.Background(), m.command[0], args...) //nolint:gosec
		m.state.executing.Stdin = os.Stdin

		isTerminal := term.IsTerminal(os.Stdout.Fd())

		// NOTE(@andreynering): We had issues with Git Bash on Windows
		// when it comes to handling PTYs, so we're falling back to
		// to redirecting stdout/stderr as usual to avoid issues.
		//nolint:nestif
		if isTerminal && runtime.GOOS == "windows" {
			m.state.executing.Stdout = io.MultiWriter(&m.state.bothbuf, &m.state.outbuf)
			m.state.executing.Stderr = io.MultiWriter(&m.state.bothbuf, &m.state.errbuf)
			_ = m.state.executing.Run()
		} else if isTerminal {
			stdoutPty, err := openPty(os.Stdout)
			if err != nil {
				return errorMsg(err)
			}
			defer stdoutPty.Close() //nolint:errcheck

			stderrPty, err := openPty(os.Stderr)
			if err != nil {
				return errorMsg(err)
			}
			defer stderrPty.Close() //nolint:errcheck

			if outUnixPty, isOutUnixPty := stdoutPty.(*xpty.UnixPty); isOutUnixPty {
				m.state.executing.Stdout = outUnixPty.Slave()
			}
			if errUnixPty, isErrUnixPty := stderrPty.(*xpty.UnixPty); isErrUnixPty {
				m.state.executing.Stderr = errUnixPty.Slave()
			}

			go io.Copy(io.MultiWriter(&m.state.bothbuf, &m.state.outbuf), stdoutPty) //nolint:errcheck
			go io.Copy(io.MultiWriter(&m.state.bothbuf, &m.state.errbuf), stderrPty) //nolint:errcheck

			if err = stdoutPty.Start(m.state.executing); err != nil {
				return errorMsg(err)
			}
			_ = xpty.WaitProcess(context.Background(), m.state.executing)
		} else {
			m.state.executing.Stdout = os.Stdout
			m.state.executing.Stderr = os.Stderr
			_ = m.state.executing.Run()
		}

		status := m.state.executing.ProcessState.ExitCode()
		if status == -1 {
			status = 1
		}

		return finishCommandMsg{
			stdout: m.state.outbuf.String(),
			stderr: m.state.errbuf.String(),
			output: m.state.bothbuf.String(),
			status: status,
		}
	}
}

func commandAbort(m *model) tea.Cmd {
	return func() tea.Msg {
		if m.state != nil && m.state.executing != nil && m.state.executing.Process != nil {
			_ = m.state.executing.Process.Signal(syscall.SIGINT)
		}
		return tea.InterruptMsg{}
	}
}

func (m model) Init() tea.Cmd {
	if m.state == nil {
		m.state = &spinState{}
	}
	return tea.Batch(
		m.spinner.Tick,
		commandStart(&m),
	)
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var out string
	if m.showStderr && m.state != nil {
		out += m.state.errbuf.String()
	}
	if m.showStdout && m.state != nil {
		out += m.state.outbuf.String()
	}

	if !m.isTTY {
		return m.title
	}

	var header string
	if m.align == "left" {
		header = m.spinner.View() + " " + m.title
	} else {
		header = m.title + " " + m.spinner.View()
	}
	return lipgloss.NewStyle().
		Padding(m.padding...).
		Render(header, "", out)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case finishCommandMsg:
		m.stdout = msg.stdout
		m.stderr = msg.stderr
		m.output = msg.output
		m.status = msg.status
		m.quitting = true
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, commandAbort(&m)
		}
	case errorMsg:
		m.err = msg
		m.quitting = true
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}
