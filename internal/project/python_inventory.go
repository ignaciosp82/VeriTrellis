package project

import (
	"bytes"
	"regexp"
	"strings"
)

var (
	pythonDefinition = regexp.MustCompile(`^(?:async[ \t]+)?(def|class)[ \t]+([\p{L}\p{N}_]+)`)
	pythonTestCase   = regexp.MustCompile(`^class[^(]*\([^)#]*TestCase\b`)
)

// pythonScope is an open class or function while its lines are read.
type pythonScope struct {
	indent int
	// path prefixes the tests of a class that pytest collects. Tests inside a
	// function or another class are not collected.
	path      string
	collected bool
	// test is the index of the test that this function declares, or -1.
	test, start int
}

// pythonTests lists the pytest functions and methods of a file by the default
// naming rules: test functions, and test methods of Test classes and of
// unittest.TestCase classes. It follows indentation, strings and brackets, and
// does not run or fully parse the file.
func pythonTests(data []byte) []declaredTest {
	var tests []declaredTest
	seen := map[string]bool{}
	var open []pythonScope
	offset := 0
	closeTo := func(indent int) {
		for len(open) != 0 && open[len(open)-1].indent >= indent {
			last := open[len(open)-1]
			if last.test >= 0 {
				tests[last.test].body = string(data[last.start:offset])
			}
			open = open[:len(open)-1]
		}
	}
	var lexer pythonLexer
	for line := range bytes.Lines(data) {
		text := strings.TrimLeft(strings.TrimPrefix(string(line), "\ufeff"), " \t\f")
		inside := lexer.inside()
		lexer.read(text)
		if !inside && strings.TrimSpace(text) != "" && text[0] != '#' {
			indent := pythonIndent(line)
			closeTo(indent)
			parent := pythonScope{collected: true}
			if len(open) != 0 {
				parent = open[len(open)-1]
			}
			if match := pythonDefinition.FindStringSubmatch(text); match != nil {
				name := match[2]
				scope := pythonScope{indent: indent, test: -1, start: offset}
				switch {
				case !parent.collected:
				case match[1] == "class":
					scope.path = parent.path + name + "::"
					scope.collected = strings.HasPrefix(name, "Test") || pythonTestCase.MatchString(text)
				case strings.HasPrefix(name, "test") && !seen[parent.path+name]:
					seen[parent.path+name] = true
					scope.test = len(tests)
					tests = append(tests, declaredTest{name: parent.path + name})
				}
				open = append(open, scope)
			}
		}
		offset += len(line)
	}
	closeTo(0)
	return tests
}

func pythonIndent(line []byte) int {
	indent := 0
	for _, char := range line {
		switch char {
		case ' ':
			indent++
		case '\t':
			indent += 8 - indent%8
		default:
			return indent
		}
	}
	return indent
}

// pythonLexer tracks whether a line continues a string, a bracket or a
// statement of the lines before it.
type pythonLexer struct {
	quote     string
	depth     int
	continued bool
}

func (lexer *pythonLexer) inside() bool {
	return lexer.quote != "" || lexer.depth != 0 || lexer.continued
}

func (lexer *pythonLexer) read(line string) {
	line = strings.TrimRight(line, "\r\n")
	lexer.continued = false
	for i := 0; i < len(line); i++ {
		if lexer.quote != "" {
			if line[i] == '\\' {
				i++
				lexer.continued = i == len(line)
			} else if strings.HasPrefix(line[i:], lexer.quote) {
				i += len(lexer.quote) - 1
				lexer.quote = ""
			}
			continue
		}
		switch line[i] {
		case '#':
			return
		case '\'', '"':
			lexer.quote = line[i : i+1]
			if triple := strings.Repeat(lexer.quote, 3); strings.HasPrefix(line[i:], triple) {
				lexer.quote = triple
				i += 2
			}
		case '(', '[', '{':
			lexer.depth++
		case ')', ']', '}':
			lexer.depth = max(0, lexer.depth-1)
		case '\\':
			lexer.continued = i == len(line)-1
		}
	}
	// Only a triple quoted string, or an escaped line end, continues a string.
	if len(lexer.quote) == 1 && !lexer.continued {
		lexer.quote = ""
	}
}
