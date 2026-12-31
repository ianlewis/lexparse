// Copyright 2025 Ian Lewis
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package lexparse_test

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/ianlewis/lexparse"
)

const (
	ignorePath lexparse.TokenType = iota
	allowPath
)

// Only an unescaped marker at the start of a line has special meaning.
//
//nolint:ireturn // A lexer state returns the next state.
func lexGitignore(_ context.Context, cur *lexparse.LexCursor) (lexparse.LexState, error) {
	for {
		switch cur.Peek() {
		case lexparse.EOF:
			return nil, io.EOF
		case '\r', '\n':
			cur.Discard()
		case '#':
			cur.DiscardTo([]string{"\n"})
		default:
			kind := ignorePath

			if cur.Peek() == '!' {
				cur.Discard()

				kind = allowPath
			}

			cur.Find([]string{"\r", "\n"})

			if cur.Width() > 0 {
				cur.Emit(kind)
				return lexparse.LexStateFn(lexGitignore), nil
			}
		}
	}
}

// Strip only unescaped trailing spaces. Keep the escapes for the glob matcher.
func trimGitignorePattern(pattern string) string {
	end := 0
	escaped := false

	for i := range len(pattern) {
		if escaped || pattern[i] != ' ' {
			end = i + 1
		}

		escaped = !escaped && pattern[i] == '\\'
	}

	return pattern[:end]
}

// Example_gitignore tokenizes .gitignore rules in order. Deciding which paths
// match, including whether a parent directory is excluded, is a separate step.
func Example_gitignore() {
	input := "# build output\r\n\n*.log  \n!keep.log\ncache/\n\\#literal\n\\!important\nspace\\  \n**/temp"
	lexer := lexparse.NewCustomLexer(strings.NewReader(input), lexparse.LexStateFn(lexGitignore))
	ctx := context.Background()

	for tok := lexer.NextToken(ctx); tok.Type != lexparse.TokenTypeEOF; tok = lexer.NextToken(ctx) {
		if pattern := trimGitignorePattern(tok.Value); pattern != "" {
			fmt.Printf("line %d: negated=%t pattern=%q\n", tok.Start.Line, tok.Type == allowPath, pattern)
		}
	}

	if err := lexer.Err(); err != nil {
		panic(err)
	}

	// Output:
	// line 3: negated=false pattern="*.log"
	// line 4: negated=true pattern="keep.log"
	// line 5: negated=false pattern="cache/"
	// line 6: negated=false pattern="\\#literal"
	// line 7: negated=false pattern="\\!important"
	// line 8: negated=false pattern="space\\ "
	// line 9: negated=false pattern="**/temp"
}
