#!/usr/bin/env python3
"""Decide whether a shell command breaks the git rules of CLAUDE.md. Used by hook-git-guard.sh.

Only real `git commit` and `git push` invocations are judged: the same words inside a quoted string,
a comment or a heredoc that writes a file are ignored. This is a guard against mistakes, not a sandbox.

usage: git-guard.py <command> | --text <text>...    prints the reason and exits 1 when the command must be blocked
"""
import glob
import os
import re
import shlex
import subprocess
import sys

PROTECTED = ("main", "master")
TEMP = re.compile(r"(wt-|worktree-agent-|working-tree-)")
ATTRIBUTION = re.compile(r"co-authored-by|generated with \[?(claude|antigravity|codex|cursor)|noreply@anthropic|claude-session|claude\.ai/code/session", re.I)
IDENTITY = re.compile(r"(?:^|\s)(?:--author\b|GIT_(?:AUTHOR|COMMITTER)_(?:NAME|EMAIL)=|user\.(?:name|email)=)")
NO_ATTRIBUTION = "the user is the only author: remove the Co-Authored-By / agent attribution"
SHELLS = ("bash", "sh", "zsh")
TYPES = "feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert"
SUBJECT = re.compile(r"(?:%s)(?:\(([^()]*)\))?!?: \S" % TYPES)
SERVICES = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "src", "services")
AREAS = ("terraform",)  # scopes allowed besides the service names
WRAPPERS = ("sudo", "env", "time", "nohup", "command", "exec", "then", "do", "else", "if", "!", "{")
SEPARATORS = set(";&|()\n")
HEREDOC = re.compile(r"(?<!<)<<(?!<)-?\s*(['\"]?)([A-Za-z_]\w*)\1")


def strip_heredocs(cmd):
    """Drop heredoc bodies (they are data), unless the heredoc feeds a shell."""
    lines, out, i = cmd.split("\n"), [], 0
    while i < len(lines):
        line = lines[i]
        out.append(line)
        i += 1
        for m in HEREDOC.finditer(line):
            end = next((j for j in range(i, len(lines)) if lines[j].strip() == m.group(2)), None)
            if end is None:
                continue
            if re.search(r"(^|[;&|]\s*)(bash|sh|zsh)\b[^;&|]*<<", line):
                out.extend(lines[i:end])
            i = end + 1
    return "\n".join(out)


def segments(cmd):
    """Split a command line into simple commands, each a list of words."""
    text = strip_heredocs(cmd).replace("\\\n", " ")
    text = re.sub(r"(?m)(^|\s)#[^\n'\"]*$", r"\1", text)  # comments without quotes
    lex = shlex.shlex(text, posix=True, punctuation_chars=";&|()<>\n")
    lex.whitespace = " \t\r"
    lex.whitespace_split = True
    lex.commenters = ""
    seg = []
    for tok in lex:
        if tok and set(tok) <= SEPARATORS:
            if seg:
                yield seg
            seg = []
        else:
            seg.append(tok)
    if seg:
        yield seg


def git_calls(cmd, depth=0):
    """Yield (directory, subcommand, args) for every git invocation in cmd."""
    for words in segments(cmd):
        if depth < 3:
            for w in words:
                for inner in re.findall(r"\$\((.*)\)|`([^`]*)`", w, re.S):
                    yield from git_calls("".join(inner), depth + 1)
        while words and (words[0] in WRAPPERS or re.match(r"[A-Za-z_]\w*=", words[0])):
            words = words[1:]
        if not words:
            continue
        name = os.path.basename(words[0])
        if name in SHELLS or name == "eval":
            if depth < 3:
                if name == "eval":
                    yield from git_calls(" ".join(words[1:]), depth + 1)
                else:
                    for i, w in enumerate(words[1:-1], 1):
                        if re.match(r"-[a-z]*c$", w):
                            yield from git_calls(words[i + 1], depth + 1)
            continue
        if name != "git":
            continue
        directory, i = ".", 1
        while i < len(words) and words[i].startswith("-"):
            if words[i] == "-C" and i + 1 < len(words):
                directory = os.path.join(directory, words[i + 1])
            i += 2 if words[i] in ("-C", "-c", "--git-dir", "--work-tree", "--namespace") else 1
        if i < len(words):
            yield directory, words[i], words[i + 1:]


def current_branch(directory):
    if not os.path.isdir(directory):
        directory = "."
    r = subprocess.run(["git", "-C", directory, "symbolic-ref", "--short", "-q", "HEAD"], capture_output=True, text=True)
    return r.stdout.strip()


def subject(cmd, args):
    """First line of the message given by -m/--message; None when the command does not show it."""
    for i, arg in enumerate(args):
        flag = re.match(r"(?:--message(?:=|$)|-[aensvq]*m)(.*)", arg, re.S)
        if not flag:
            continue
        message = flag.group(1) or "".join(args[i + 1:i + 2])
        if message.startswith("$("):
            body = re.search(r"\bcommit\b[^\n]*?<<-?\s*['\"]?\w+['\"]?[^\n]*\n\s*([^\n]*)", cmd)
            return body.group(1) if body else None
        if message.startswith("$"):
            return None
        return message.strip().split("\n")[0]
    return None


def bad_message(line):
    match = SUBJECT.match(line)
    if not match:
        return "commit message must follow Conventional Commits: <type>(<service>): <description>"
    services = {os.path.basename(p) for p in glob.glob(os.path.join(SERVICES, "*", "*"))}
    scopes = services | set(AREAS)
    if match.group(1) is not None and match.group(1) not in scopes:
        return f"commit scope must be one of {', '.join(sorted(scopes))}, or left out"
    return None


def writes_pr(cmd):
    """True when cmd runs `gh pr create|edit|merge`."""
    for words in segments(cmd):
        for i, word in enumerate(words):
            if os.path.basename(word) == "gh" and words[i + 1:i + 2] == ["pr"] and words[i + 2:i + 3] in (["create"], ["edit"], ["merge"]):
                return True
    return False


def judge(cmd):
    if writes_pr(cmd) and ATTRIBUTION.search(cmd):
        return NO_ATTRIBUTION
    for directory, sub, args in git_calls(cmd):
        if sub not in ("commit", "push"):
            continue
        branch = current_branch(directory)
        if sub == "commit":
            if branch in PROTECTED:
                return f"do not commit on {branch}; create a branch and open a PR"
            if ATTRIBUTION.search(cmd):
                return NO_ATTRIBUTION
            if IDENTITY.search(strip_heredocs(cmd)):
                return "commit with the configured git identity: no author or committer override"
            line = subject(cmd, args)
            if line is not None and bad_message(line):
                return bad_message(line)
            continue
        if branch in PROTECTED:
            return f"never push from {branch}"
        positional = [a for a in args if not a.startswith("-")]
        for ref in positional:
            dest = ref.lstrip("+").split(":")[-1].removeprefix("refs/heads/")
            if dest in PROTECTED:
                return f"never push to {dest}"
            if TEMP.match(dest):
                return "temp branches stay local; push the commits to the task branch (git push origin HEAD:<task-branch>)"
        if TEMP.match(branch) and not any(re.match(r"\+?HEAD:.+", r) for r in positional):
            return "on a temp branch push only as: git push origin HEAD:<task-branch>"
    return None


def main(argv):
    if argv[1:2] == ["--text"]:  # PR or commit text sent through a GitHub tool
        if ATTRIBUTION.search("\n".join(argv[2:])):
            print(NO_ATTRIBUTION)
            return 1
        return 0
    cmd = argv[1] if len(argv) > 1 else ""
    try:
        reason = judge(cmd)
    except ValueError:  # unbalanced quotes: cannot parse, so block only if it looks like a commit or push
        reason = "cannot parse this command; run the git commit or push on its own" if re.search(r"\bgit\b.*\b(commit|push)\b", cmd) else None
    if reason:
        print(reason)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
