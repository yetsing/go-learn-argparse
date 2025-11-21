package go_learn_argparse

import (
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type NArgsPattern int
type DefaultArguments int

const (
	NArgsPatternOptional NArgsPattern = iota
	NArgsPatternAny
	NArgsPatternAtLeastOne
)

const (
	DefaultArgumentsNone DefaultArguments = iota
	DefaultArgumentsHelp
	DefaultArgumentsVersion
	DefaultArgumentsAll = DefaultArgumentsHelp | DefaultArgumentsVersion
)

//region _NArgsRange

type _NArgsRange struct {
	min int
	max int
}

func newNArgsRange(minimum, maximum int) *_NArgsRange {
	return &_NArgsRange{min: minimum, max: maximum}
}

func (r *_NArgsRange) contains(value int) bool {
	return r.min <= value && value <= r.max
}

func (r *_NArgsRange) isExact() bool {
	return r.min == r.max
}

func (r *_NArgsRange) isRightBounded() bool {
	return r.max < math.MaxInt
}

func (r *_NArgsRange) getMin() int {
	return r.min
}

func (r *_NArgsRange) getMax() int {
	return r.max
}

func (r *_NArgsRange) String() string {
	if r.min == r.max {
		return fmt.Sprintf("[nargs: %d] ", r.min)
	} else {
		if r.max == math.MaxInt {
			return fmt.Sprintf("[nargs: %d or more] ", r.min)
		} else {
			return fmt.Sprintf("[nargs: %d..%d] ", r.min, r.max)
		}
	}
}

func (r *_NArgsRange) Equals(rhs *_NArgsRange) bool {
	return r.min == rhs.min && r.max == rhs.max
}

//endregion

//region Argument

type Argument struct {
	names            []string
	usedName         string
	help             string
	metavar          string
	defaultValue     interface{}
	defaultValueRepr string
	defaultValueStr  string // use for checking defaultValue against choices
	implicitValue    interface{}
	choices          []string
	valuedActions    []func(string) interface{}
	voidActions      []func(string)
	defaultAction    func(string) interface{}
	values           []interface{}
	numArgsRange     *_NArgsRange

	acceptsOptionalLikeValue bool // 是否接收命令行剩余参数
	isOptional               bool
	isRequired               bool
	isRepeatable             bool
	isUsed                   bool
	isHidden                 bool

	prefixChars         string
	usageNewlineCounter int
	groupIdx            int
}

func newArgument(prefixChars string, a []string) *Argument {
	argument := &Argument{
		defaultAction: func(s string) interface{} { return s },
		numArgsRange:  newNArgsRange(1, 1),
		defaultValue:  nil,
		implicitValue: nil,
		choices:       nil,

		acceptsOptionalLikeValue: false,
		isOptional:               false,
		isRequired:               false,
		isRepeatable:             false,
		isUsed:                   false,
		isHidden:                 false,

		prefixChars:         prefixChars,
		usageNewlineCounter: 0,
		groupIdx:            0,
	}

	argument.names = append(argument.names, a...)
	// 实现相同的排序逻辑：先按长度排序，长度相同按字典序
	sort.Slice(argument.names, func(i, j int) bool {
		// 相当于：return lhs.size() == rhs.size() ? lhs < rhs : lhs.size() < rhs.size()
		if len(argument.names[i]) == len(argument.names[j]) {
			return argument.names[i] < argument.names[j]
		}
		return len(argument.names[i]) < len(argument.names[j])
	})

	for _, name := range a {
		if isOptional(name, prefixChars) {
			argument.isOptional = true
			break
		}
	}

	return argument
}

//region public method

func (arg *Argument) Help(help_text string) *Argument {
	arg.help = help_text
	return arg
}

func (arg *Argument) Metavar(metavar string) *Argument {
	arg.metavar = metavar
	return arg
}

func (arg *Argument) DefaultValue(value interface{}) *Argument {
	arg.numArgsRange = newNArgsRange(0, math.MaxInt)
	arg.defaultValueRepr = fmt.Sprintf("%v", value)
	if v, ok := value.(string); ok {
		arg.defaultValueRepr = fmt.Sprintf("%q", v)
	}
	arg.defaultValueStr = fmt.Sprintf("%s", value)
	arg.defaultValue = value
	return arg
}

func (arg *Argument) Required() *Argument {
	arg.isRequired = true
	return arg
}

func (arg *Argument) ImplicitValue(value interface{}) *Argument {
	arg.implicitValue = value
	arg.numArgsRange = newNArgsRange(0, 0)
	return arg
}

func (arg *Argument) Flag() *Argument {
	arg.DefaultValue(false)
	arg.ImplicitValue(true)
	return arg
}

func (arg *Argument) Action(f func(a string)) *Argument {
	arg.voidActions = append(arg.voidActions, f)
	return arg
}

func (arg *Argument) Actionv(f func(a string) interface{}) *Argument {
	arg.valuedActions = append(arg.valuedActions, f)
	return arg
}

func (arg *Argument) StoreInfoBool(v *bool) *Argument {
	if arg.defaultValue == nil && arg.implicitValue == nil {
		arg.Flag()
	}
	if arg.defaultValue != nil {
		if b, ok := arg.defaultValue.(bool); ok {
			*v = b
		} else {
			panic(fmt.Sprintf("%v(%T) is not a bool", arg.defaultValue, arg.defaultValue))
		}
	}
	arg.Actionv(func(s string) interface{} {
		*v = true
		return true
	})
	return arg
}

func (arg *Argument) StoreInfoInt(v *int) *Argument {
	if arg.defaultValue != nil {
		if b, ok := arg.defaultValue.(int); ok {
			*v = b
		} else {
			panic(fmt.Sprintf("%v(%T) is not a int", arg.defaultValue, arg.defaultValue))
		}
	}
	arg.Actionv(func(s string) interface{} {
		var err error
		*v, err = strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return *v
	})
	return arg
}

func (arg *Argument) StoreInfoFloat(v *float64) *Argument {
	if arg.defaultValue != nil {
		if b, ok := arg.defaultValue.(float64); ok {
			*v = b
		} else {
			panic(fmt.Sprintf("%v(%T) is not a float64", arg.defaultValue, arg.defaultValue))
		}
	}
	arg.Actionv(func(s string) interface{} {
		var err error
		*v, err = strconv.ParseFloat(s, 64)
		if err != nil {
			panic(err)
		}
		return *v
	})
	return arg
}

func (arg *Argument) StoreInfoString(v *string) *Argument {
	if arg.defaultValue != nil {
		if b, ok := arg.defaultValue.(string); ok {
			*v = b
		} else {
			panic(fmt.Sprintf("%v(%T) is not a string", arg.defaultValue, arg.defaultValue))
		}
	}
	arg.Actionv(func(s string) interface{} {
		*v = s
		return *v
	})
	return arg
}

func (arg *Argument) Append() *Argument {
	arg.isRepeatable = true
	return arg
}

// Hidden Cause the argument to be invisible in usage and help
func (arg *Argument) Hidden() *Argument {
	arg.isHidden = true
	return arg
}

func (arg *Argument) Integer() *Argument {
	arg.Actionv(func(s string) interface{} {
		var err error
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return n
	})
	return arg
}

func (arg *Argument) Float() *Argument {
	arg.Actionv(func(s string) interface{} {
		var err error
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			panic(err)
		}
		return n
	})
	return arg
}

func (arg *Argument) NArgs1(n int) *Argument {
	arg.numArgsRange = newNArgsRange(n, n)
	return arg
}

func (arg *Argument) NArgs2(min, max int) *Argument {
	arg.numArgsRange = newNArgsRange(min, max)
	return arg
}

func (arg *Argument) NArgsp(pattern NArgsPattern) *Argument {
	switch pattern {
	case NArgsPatternOptional:
		arg.numArgsRange = newNArgsRange(0, 1)
	case NArgsPatternAny:
		arg.numArgsRange = newNArgsRange(0, math.MaxInt)
	case NArgsPatternAtLeastOne:
		arg.numArgsRange = newNArgsRange(1, math.MaxInt)
	}
	return arg
}

func (arg *Argument) Remaining() *Argument {
	arg.acceptsOptionalLikeValue = true
	return arg.NArgsp(NArgsPatternAny)
}

func (arg *Argument) AddChoice(choice string) *Argument {
	arg.choices = append(arg.choices, choice)
	return arg
}

func (arg *Argument) Choices(choices ...string) *Argument {
	if len(choices) == 0 {
		panic("Zero choices provided")
	}
	arg.choices = append(arg.choices, choices...)
	return arg
}

func (arg *Argument) ChoicesInt(choices ...int) *Argument {
	if len(choices) == 0 {
		panic("Zero choices provided")
	}
	for _, choice := range choices {
		arg.choices = append(arg.choices, strconv.Itoa(choice))
	}
	return arg
}

func (arg *Argument) GetArgumentsLength() int {
	namesSize := 0
	for _, name := range arg.names {
		namesSize += len(name)
	}

	if isPositional(arg.names[0], arg.prefixChars) {
		// A set metavar means this replaces the names
		if len(arg.metavar) != 0 {
			// Indent and metavar
			return 2 + len(arg.metavar)
		}

		// Indent and space-separated
		return 2 + namesSize + len(arg.names) - 1
	}
	// Is an option - include both names _and_ metavar
	// size = text + (", " between names)
	size := namesSize + 2*(len(arg.names)-1)
	if len(arg.metavar) != 0 && arg.numArgsRange.Equals(newNArgsRange(1, 1)) {
		size += len(arg.metavar) + 1
	}
	return size + 2 // indent
}

func (arg *Argument) Equals(other interface{}) bool {
	switch other := other.(type) {
	case int, bool, float64, string:
		return other == arg.get1()
	default:
		return reflect.DeepEqual(other, arg.get2())
	}
}

func (arg *Argument) String() string {
	//var sb *strings.Builder
	//sb.WriteString("  ") // indent
	//if isPositional(arg.names[0], arg.prefixChars) {
	//	if len(arg.metavar) != 0 {
	//		sb.WriteString(arg.metavar)
	//	} else {
	//		sb.WriteString(strings.Join(arg.names, " "))
	//	}
	//} else {
	//	sb.WriteString(strings.Join(arg.names, ", "))
	//	// If we have a metavar, and one narg - print the metavar
	//	if len(arg.metavar) != 0 && arg.numArgsRange == newNArgsRange(1, 1) {
	//		sb.WriteString(" " + arg.metavar)
	//	} else if len(arg.metavar) != 0 && arg.numArgsRange.getMin() == arg.numArgsRange.getMax() && strings.Contains(arg.metavar, "> <") {
	//		sb.WriteString(" " + arg.metavar)
	//	}
	//}
	//
	//// align multiline help message
	//namePadding := strings.Repeat(" ", len(sb.String()))
	return ""
}

//endregion

//region private method

// findDefaultValueInChoicesOrThrow 确保默认值在 choices 里面
func (arg *Argument) findDefaultValueInChoicesOrThrow() {
	if arg.defaultValue != nil {
		if !slices.Contains(arg.choices, arg.defaultValueStr) {
			choicesAsCSV := strings.Join(arg.choices, ", ")
			panic(fmt.Sprintf("Invalid default value %s - allowed options: {%s}", arg.defaultValueRepr, choicesAsCSV))
		}
	}
}

func (arg *Argument) isValueInChoices(v string) bool {
	return slices.Contains(arg.choices, v)
}

func (arg *Argument) throwInvalidArgumentsError(option string) {
	choicesAsCSV := strings.Join(arg.choices, ", ")
	panic(fmt.Sprintf("Invalid argument %q - allowed options: {%s}", option, choicesAsCSV))
}

// consume The dry_run parameter can be set to true to avoid running the actions,
// and setting m_is_used. This may be used by a pre-processing step to do
// a first iteration over arguments.
func (arg *Argument) consume(args []string, usedName string, dryRun bool) int {
	if !arg.isRepeatable && arg.isUsed {
		panic(fmt.Sprintf("Duplicate argument %s", usedName))
	}
	arg.usedName = usedName

	passedOptions := 0

	if arg.choices != nil {
		// Check each value in (start, end) and make sure
		// it is in the list of allowed choices/options
		maxNumberOfArgs := arg.numArgsRange.getMax()
		minNumberOfArgs := arg.numArgsRange.getMin()
		argsLength := len(args)
		for i := 0; i < argsLength; i++ {
			if arg.isValueInChoices(args[i]) {
				passedOptions++
				continue
			}

			if passedOptions >= minNumberOfArgs && passedOptions <= maxNumberOfArgs {
				break
			}

			arg.throwInvalidArgumentsError(args[i])
		}
	}

	numArgsMax := arg.numArgsRange.getMax()
	if arg.choices != nil {
		numArgsMax = passedOptions
	}
	numArgsMin := arg.numArgsRange.getMin()
	if numArgsMax == 0 {
		// flag 选项，不消耗任何参数
		if !dryRun {
			arg.values = append(arg.values, arg.implicitValue)
			for _, action := range arg.valuedActions {
				action("")
			}
			for _, action := range arg.voidActions {
				action("")
			}
			if len(arg.voidActions) == 0 && len(arg.valuedActions) == 0 {
				arg.defaultAction("")
			}
			arg.isUsed = true
		}
		return 0
	}

	dist := len(args)
	if dist >= numArgsMin {
		end := len(args)
		if numArgsMax < dist {
			end = numArgsMax
		}
		if !arg.acceptsOptionalLikeValue {
			for i := 0; i < end; i++ {
				if isOptional(args[i], arg.prefixChars) {
					end = i
					break
				}
			}
			dist = end
			if dist < numArgsMin {
				panic(fmt.Sprintf("Too few arguments for '%s'.", arg.usedName))
			}
		}
		if !dryRun {
			for _, action := range arg.valuedActions {
				for i := 0; i < end; i++ {
					v := action(args[i])
					arg.values = append(arg.values, v)
				}
			}
			autoFill := arg.defaultValue == nil && !arg.acceptsOptionalLikeValue
			for _, action := range arg.voidActions {
				for i := 0; i < end; i++ {
					action(args[i])
					if autoFill {
						// 处理类似 -vvv 这样纯计数的场景
						arg.values = append(arg.values, nil)
					}
				}
			}
			if len(arg.voidActions) == 0 && len(arg.valuedActions) == 0 {
				for i := 0; i < end; i++ {
					v := arg.defaultAction(args[i])
					arg.values = append(arg.values, v)
				}
			}
			arg.isUsed = true
		}
		return end
	}

	if arg.defaultValue != nil {
		if !dryRun {
			arg.isUsed = true
		}
		return 0
	}
	panic(fmt.Sprintf("Too few arguments for '%s'.", usedName))
}

func (arg *Argument) validate() {
	if arg.isOptional {
		if !arg.isUsed && arg.defaultValue == nil && arg.isRequired {
			arg.throwRequiredArgNotUsedError()
		}
		if arg.isUsed && arg.isRequired && len(arg.values) == 0 {
			arg.throwRequiredArgNoValueProvidedError()
		}
	} else {
		if !arg.numArgsRange.contains(len(arg.values)) && arg.defaultValue == nil {
			arg.throwNArgsRangeValidationError()
		}
	}

	if arg.choices != nil {
		// Make sure the default value (if provided)
		// is in the list of choices
		arg.findDefaultValueInChoicesOrThrow()
	}
}

func (arg *Argument) getNamesCSV(separator string) string {
	return strings.Join(arg.names, separator)
}

func (arg *Argument) getUsageFull() string {
	var usage []string
	usage = append(usage, arg.getNamesCSV("/"))
	metavar := "VAR"
	if arg.metavar != "" {
		metavar = arg.metavar
	}
	if arg.numArgsRange.getMax() > 0 {
		usage = append(usage, " ", metavar)
		if arg.numArgsRange.getMax() > 0 {
			usage = append(usage, "...")
		}
	}
	return strings.Join(usage, "")
}

func (arg *Argument) getInlineUsage() string {
	return ""
}

func (arg *Argument) throwNArgsRangeValidationError() {
	var stream []string
	if arg.usedName != "" {
		stream = append(stream, arg.usedName, ": ")
	} else {
		stream = append(stream, arg.names[0], ": ")
	}
	if arg.numArgsRange.isExact() {
		stream = append(stream, fmt.Sprintf("%d", arg.numArgsRange.getMin()))
	} else if arg.numArgsRange.isRightBounded() {
		stream = append(stream, fmt.Sprintf("%d to %d", arg.numArgsRange.getMin(), arg.numArgsRange.getMax()))
	} else {
		stream = append(stream, fmt.Sprintf("%d or more", arg.numArgsRange.getMin()))
	}
	stream = append(stream, fmt.Sprintf(" arguments(s) expected. %d provided.", len(arg.values)))
	panic(strings.Join(stream, ""))
}

func (arg *Argument) throwRequiredArgNotUsedError() {
	panic(fmt.Sprintf("%s: required.", arg.names[0]))
}

func (arg *Argument) throwRequiredArgNoValueProvidedError() {
	panic(fmt.Sprintf("%s: no value provided.", arg.names[0]))
}

func (arg *Argument) getString() string {
	if len(arg.values) != 0 {
		if v, ok := arg.values[0].(string); ok {
			return v
		} else {
			panic(fmt.Sprintf("Expected string value. Got %T", arg.values[0]))
		}
	}
	if arg.defaultValue != nil {
		if v, ok := arg.defaultValue.(string); ok {
			return v
		} else {
			panic(fmt.Sprintf("Expected string value. Got %T", arg.defaultValue))
		}
	}
	panic(fmt.Sprintf("No value provided for '%s'.", arg.names[len(arg.names)-1]))
}

// get1 return single value (such as int)
func (arg *Argument) get1() interface{} {
	if len(arg.values) != 0 {
		return arg.values[0]
	}
	if arg.defaultValue != nil {
		return arg.defaultValue
	}
	panic(fmt.Sprintf("No value provided for '%s'.", arg.names[len(arg.names)-1]))
}

func stringSliceToInterface(slice []string) []interface{} {
	result := make([]interface{}, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}

func intSliceToInterface(slice []int) []interface{} {
	result := make([]interface{}, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}

func float64ToInterface(slice []float64) []interface{} {
	result := make([]interface{}, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}

// get2 return container value (such []string)
func (arg *Argument) get2() []interface{} {
	if len(arg.values) != 0 {
		return arg.values
	}
	if arg.defaultValue != nil {
		switch v := arg.defaultValue.(type) {
		case []string:
			return stringSliceToInterface(v)
		case []int:
			return intSliceToInterface(v)
		case []float64:
			return float64ToInterface(v)
		case []interface{}:
			return v
		default:
			panic(fmt.Sprintf("Expected slices, but got %T", arg.defaultValue))
		}
	}
	if !arg.acceptsOptionalLikeValue {
		// 处理 flag 类参数
		return arg.values
	}
	panic(fmt.Sprintf("No value provided for '%s'.", arg.names[len(arg.names)-1]))
}

func (arg *Argument) setUsageNewlineCounter(i int) {
	arg.usageNewlineCounter = i
}

func (arg *Argument) setGroupIdx(i int) {
	arg.groupIdx = i
}

//endregion

//endregion

// region MutuallyExclusiveGroup

type MutuallyExclusiveGroup struct {
	parent   *ArgumentParser
	required bool
	elements []*Argument
}

func NewMutuallyExclusiveGroup(parent *ArgumentParser, required bool) *MutuallyExclusiveGroup {
	m := &MutuallyExclusiveGroup{
		parent:   parent,
		required: required,
	}
	return m
}

func (m *MutuallyExclusiveGroup) AddArgument(args ...string) *Argument {
	argument := m.parent.AddArgument(args...)
	m.elements = append(m.elements, argument)
	argument.setUsageNewlineCounter(m.parent.usageNewlineCounter)
	argument.setGroupIdx(len(m.parent.groupNames))
	return argument
}

// endregion

//region ArgumentParser

type Option func(*ArgumentParser)

type ArgumentParser struct {
	programName             string
	version                 string
	description             string
	epilog                  string
	addDefaultArguments     DefaultArguments
	exitOnDefaultArguments  bool
	prefixChars             string
	assignChars             string
	isParsed                bool
	positionalArguments     []*Argument
	optionalArguments       []*Argument
	argumentMap             map[string]*Argument
	parserPath              string
	subparsers              []*ArgumentParser
	subparserMap            map[string]*ArgumentParser
	subparserUsed           map[string]bool
	mutuallyExclusiveGroups []*MutuallyExclusiveGroup
	suppress                bool
	usageMaxLineWidth       int
	usageBreakOnMutex       bool
	usageNewlineCounter     int
	groupNames              []string
	out                     io.Writer
}

func ArgumentParserWithProgramName(programName string) Option {
	return func(ap *ArgumentParser) {
		ap.programName = programName
	}
}

func ArgumentParserWithVersion(version string) Option {
	return func(ap *ArgumentParser) {
		ap.version = version
	}
}

func ArgumentParserWithDefaultArguments(addArgs DefaultArguments) Option {
	return func(ap *ArgumentParser) {
		ap.addDefaultArguments = addArgs
	}
}

func ArgumentParserWithExitOnDefaultArguments(exitOnDefaultArguments bool) Option {
	return func(ap *ArgumentParser) {
		ap.exitOnDefaultArguments = exitOnDefaultArguments
	}
}

func ArgumentParserWithOutput(out io.Writer) Option {
	return func(ap *ArgumentParser) {
		ap.out = out
	}
}

func NewArgumentParser(opts ...Option) *ArgumentParser {
	ap := &ArgumentParser{
		programName:            "",
		version:                "1.0",
		addDefaultArguments:    DefaultArgumentsAll,
		exitOnDefaultArguments: true,
		prefixChars:            "-",
		assignChars:            "=",
		isParsed:               false,
		argumentMap:            make(map[string]*Argument),
		subparserMap:           make(map[string]*ArgumentParser),
		subparserUsed:          make(map[string]bool),
		suppress:               false,
		usageMaxLineWidth:      math.MaxInt,
		usageBreakOnMutex:      false,
		usageNewlineCounter:    0,
		out:                    os.Stdout,
	}

	for _, opt := range opts {
		opt(ap)
	}

	ap.parserPath = ap.programName

	if (ap.addDefaultArguments & DefaultArgumentsHelp) == DefaultArgumentsHelp {
		ap.AddArgument("-h", "--help").Action(func(a string) {
			_, err := fmt.Fprintf(ap.out, "%s", ap.help())
			if err != nil {
				panic(err)
			}
			if ap.exitOnDefaultArguments {
				os.Exit(0)
			}
		}).
			DefaultValue(false).
			Help("shows help message and exits").
			ImplicitValue(true).
			NArgs1(0)
	}

	if (ap.addDefaultArguments & DefaultArgumentsVersion) == DefaultArgumentsVersion {
		ap.AddArgument("-v", "--version").Action(func(a string) {
			_, err := fmt.Fprintf(ap.out, "%s\n", ap.version)
			if err != nil {
				panic(err)
			}
			if ap.exitOnDefaultArguments {
				os.Exit(0)
			}
		}).
			DefaultValue(false).
			Help("prints version information and exits").
			ImplicitValue(true).
			NArgs1(0)
	}

	return ap
}

//region public method

func (ap *ArgumentParser) AddArgument(args ...string) *Argument {
	argument := newArgument(ap.prefixChars, args)
	if argument.isOptional {
		ap.optionalArguments = append(ap.optionalArguments, argument)
	} else {
		ap.positionalArguments = append(ap.positionalArguments, argument)
	}
	argument.setUsageNewlineCounter(ap.usageNewlineCounter)
	argument.setGroupIdx(len(ap.groupNames))

	ap.indexArgument(argument)
	return argument
}

func (ap *ArgumentParser) AddUsageNewline() *ArgumentParser {
	ap.usageNewlineCounter++
	return ap
}

func (ap *ArgumentParser) AddDescription(description string) *ArgumentParser {
	ap.description = description
	return ap
}

func (ap *ArgumentParser) AddEpilog(epilog string) *ArgumentParser {
	ap.epilog = epilog
	return ap
}

// AddHiddenAliasFor Add a un-documented/hidden alias for an argument.
// Ideally we'd want this to be a method of Argument, but Argument
// does not own its owing ArgumentParser.
func (ap *ArgumentParser) AddHiddenAliasFor(arg *Argument, alias string) *ArgumentParser {
	for _, it := range ap.optionalArguments {
		if it == arg {
			ap.argumentMap[alias] = it
			return ap
		}
	}
	panic("Argument is not an optional argument of this parser")
}

// ArgumentAt Getter for arguments and subparsers.
func (ap *ArgumentParser) ArgumentAt(name string) *Argument {
	if a, ok := ap.argumentMap[name]; ok {
		return a
	} else {
		panic("No such argument: " + name)
	}
}

func (ap *ArgumentParser) ParseArgs(arguments []string) {
	ap.parseArgsInternal(arguments)
	// Check if all argument are parsed
	for _, arg := range ap.argumentMap {
		arg.validate()
	}

	// todo mutually exclusive group
}

func (ap *ArgumentParser) GetString(name string) string {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	value := argument.get1()
	if v, ok := value.(string); ok {
		return v
	} else {
		panic(fmt.Sprintf("Argument '%s' value %v(%T) is not a string.", name, value, value))
	}
}

func (ap *ArgumentParser) GetInt(name string) int {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	value := argument.get1()
	if v, ok := value.(int); ok {
		return v
	} else {
		panic(fmt.Sprintf("Argument '%s' value %v(%T) is not an int.", name, value, value))
	}
}

func (ap *ArgumentParser) GetBool(name string) bool {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	value := argument.get1()
	if v, ok := value.(bool); ok {
		return v
	} else {
		panic(fmt.Sprintf("Argument '%s' value %v(%T) is not a bool.", name, value, value))
	}
}

func (ap *ArgumentParser) GetStringSlice(name string) []string {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	values := argument.get2()
	var ret []string
	for _, v := range values {
		s, ok := v.(string)
		if ok {
			ret = append(ret, s)
		} else {
			panic(fmt.Sprintf("Argument '%s' contain invalid value %v(%T) in string slice.", name, v, v))
		}
	}
	return ret
}

func (ap *ArgumentParser) GetIntSlice(name string) []int {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	values := argument.get2()
	var ret []int
	for _, v := range values {
		s, ok := v.(int)
		if ok {
			ret = append(ret, s)
		} else {
			panic(fmt.Sprintf("Argument '%s' contain invalid value %v(%T) in int slice.", name, v, v))
		}
	}
	return ret
}

func (ap *ArgumentParser) GetFloatSlice(name string) []float64 {
	if !ap.isParsed {
		panic("Nothing parsed, no arguments are available.")
	}
	argument := ap.getArgument(name)
	values := argument.get2()
	var ret []float64
	for _, v := range values {
		s, ok := v.(float64)
		if ok {
			ret = append(ret, s)
		} else {
			panic(fmt.Sprintf("Argument '%s' contain invalid value %v(%T) in float slice.", name, v, v))
		}
	}
	return ret
}

func (ap *ArgumentParser) IsUsed(name string) bool {
	return ap.getArgument(name).isUsed
}

func (ap *ArgumentParser) String() string {
	var sb strings.Builder
	longestArgLength := ap.getLengthOfLongestArgument()

	sb.WriteString(ap.usage())
	sb.WriteString("\n\n")

	if len(ap.description) > 0 {
		sb.WriteString(ap.description)
		sb.WriteString("\n\n")
	}

	hasVisiblePositionalArgs := false
	for _, arg := range ap.positionalArguments {
		if !arg.isHidden {
			hasVisiblePositionalArgs = true
			break
		}
	}
	if hasVisiblePositionalArgs {
		sb.WriteString("Positional Arguments:\n")
	}

	for _, argument := range ap.positionalArguments {
		if !argument.isHidden {
			s := argument.String()
			sb.WriteString(s)
			sb.WriteString(strings.Repeat(" ", longestArgLength-len(s)))
		}
	}

	if len(ap.optionalArguments) > 0 {
		if hasVisiblePositionalArgs {
			sb.WriteString("\n")
		}
		sb.WriteString("Optional Arguments:\n")
	}

	for _, argument := range ap.optionalArguments {
		if argument.groupIdx == 0 && !argument.isHidden {
			s := argument.String()
			sb.WriteString(s)
			sb.WriteString(strings.Repeat(" ", longestArgLength-len(s)))
		}
	}

	for i := 0; i < len(ap.groupNames); i++ {
		sb.WriteString("\n")
		sb.WriteString(ap.groupNames[i])
		sb.WriteString(" (detailed usage):\n")
		for _, argument := range ap.positionalArguments {
			if argument.groupIdx == i+1 && !argument.isHidden {
				s := argument.String()
				sb.WriteString(s)
				sb.WriteString(strings.Repeat(" ", longestArgLength-len(s)))
			}
		}
	}

	hasVisibleSubcommands := false
	for _, subparser := range ap.subparserMap {
		if !subparser.suppress {
			hasVisibleSubcommands = true
			break
		}
	}

	if hasVisibleSubcommands {
		if len(ap.positionalArguments) > 0 || len(ap.optionalArguments) > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("Subcommands:\n")
		for command, subparser := range ap.subparserMap {
			if subparser.suppress {
				continue
			}

			sb.WriteString("  ")
			sb.WriteString(strings.Repeat(" ", longestArgLength-2))
			sb.WriteString(command)
			sb.WriteString(" ")
			sb.WriteString(ap.description)
			sb.WriteString("\n")
		}
	}

	if len(ap.epilog) != 0 {
		sb.WriteString("\n")
		sb.WriteString(ap.epilog)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

//endregion

//region private method

func (ap *ArgumentParser) getBelongingMutex(arg *Argument) *MutuallyExclusiveGroup {
	for _, mutex := range ap.mutuallyExclusiveGroups {
		if slices.Contains(mutex.elements, arg) {
			return mutex
		}
	}
	return nil
}

func (ap *ArgumentParser) help() string {
	return ap.String()
}

// Format usage part of help only
func (ap *ArgumentParser) usage() string {
	var sb strings.Builder

	curline := "Usage: "
	curline += ap.parserPath
	multilineUsage := ap.usageMaxLineWidth < math.MaxInt
	indentSize := len(curline)

	dealWithOptionsOfGroup := func(groupIdx int) bool {
		foundOptions := false
		// Add any options inline here
		var curMutex *MutuallyExclusiveGroup
		usageNewlineCounter := -1
		for _, argument := range ap.optionalArguments {
			if argument.isHidden {
				continue
			}
			if multilineUsage {
				if argument.groupIdx != groupIdx {
					continue
				}
				if usageNewlineCounter != argument.usageNewlineCounter {
					if usageNewlineCounter >= 0 {
						if len(curline) > indentSize {
							sb.WriteString(curline)
							sb.WriteByte('\n')
							curline = strings.Repeat(" ", indentSize)
						}
					}
					usageNewlineCounter = argument.usageNewlineCounter
				}
			}
			foundOptions = true
			argInlineUsage := argument.getInlineUsage()
			argMutex := ap.getBelongingMutex(argument)
			if curMutex != nil && argMutex == nil {
				curline += "]"
				if ap.usageBreakOnMutex {
					sb.WriteString(curline)
					sb.WriteByte('\n')
					curline = strings.Repeat(" ", indentSize)
				}
			} else if curMutex == nil && argMutex != nil {
				if (ap.usageBreakOnMutex && len(curline) > indentSize) || len(curline)+3+len(argInlineUsage) > ap.usageMaxLineWidth {
					sb.WriteString(curline)
					sb.WriteByte('\n')
					curline = strings.Repeat(" ", indentSize)
				}
				curline += " ["
			} else if curMutex != nil && argMutex != nil {
				if curMutex != argMutex {
					curline += "]"
					if ap.usageBreakOnMutex || len(curline)+3+len(argInlineUsage) > ap.usageMaxLineWidth {
						sb.WriteString(curline)
						sb.WriteByte('\n')
						curline = strings.Repeat(" ", indentSize)
					}
					curline += " ["
				} else {
					curline += "|"
				}
			}
			curMutex = argMutex
			if len(curline) != indentSize && len(curline)+1+len(argInlineUsage) > ap.usageMaxLineWidth {
				sb.WriteString(curline)
				sb.WriteByte('\n')
				curline = strings.Repeat(" ", indentSize)
				curline += " "
			} else if curMutex == nil {
				curline += " "
			}
			curline += argInlineUsage
		}
		if curMutex != nil {
			curline += "]"
		}
		return foundOptions
	}

	foundOptions := dealWithOptionsOfGroup(0)

	if foundOptions && multilineUsage && len(ap.positionalArguments) > 0 {
		sb.WriteString(curline)
		sb.WriteByte('\n')
		curline = strings.Repeat(" ", indentSize)
	}
	// Put positional arguments after the optionals
	for _, argument := range ap.positionalArguments {
		if argument.isHidden {
			continue
		}
		posArg := argument.metavar
		if len(argument.metavar) == 0 {
			posArg = argument.names[0]
		}
		if len(curline)+1+len(posArg) > ap.usageMaxLineWidth {
			sb.WriteString(curline)
			sb.WriteByte('\n')
			curline = strings.Repeat(" ", indentSize)
		}
		curline += " "
		if argument.numArgsRange.getMin() == 0 && !argument.numArgsRange.isRightBounded() {
			curline += "["
			curline += posArg
			curline += "]..."
		} else if argument.numArgsRange.getMin() == 1 && !argument.numArgsRange.isRightBounded() {
			curline += posArg
			curline += "..."
		} else {
			curline += posArg
		}
	}

	if multilineUsage {
		// Display options of other groups
		for i := 0; i < len(ap.groupNames); i++ {
			sb.WriteString(curline)
			sb.WriteByte('\n')
			sb.WriteByte('\n')
			sb.WriteString(ap.groupNames[i])
			sb.WriteString(":")
			sb.WriteByte('\n')
			curline = strings.Repeat(" ", indentSize)
			dealWithOptionsOfGroup(i + 1)
		}
	}

	sb.WriteString(curline)

	// Put subcommands after positional arguments
	if len(ap.subparserMap) > 0 {
		sb.WriteString(" {")
		i := 0
		for command, subparser := range ap.subparserMap {
			if subparser.suppress {
				continue
			}

			if i == 0 {
				sb.WriteString(command)
			} else {
				sb.WriteString(",")
				sb.WriteString(command)
			}
			i++
		}
		sb.WriteString("}")
	}
	return sb.String()
}

func (ap *ArgumentParser) getLengthOfLongestArgument() int {
	if len(ap.argumentMap) == 0 {
		return 0
	}
	maxSize := 0
	for _, arg := range ap.argumentMap {
		n := arg.GetArgumentsLength()
		if n > maxSize {
			maxSize = n
		}
	}
	// TODO subparser
	return maxSize
}

func (ap *ArgumentParser) preprocessArguments(rawArguments []string) []string {
	var arguments []string
	for _, arg := range rawArguments {

		argumentStartsWithPrefixChars := func(a string) bool {
			if a != "" {
				legalPrefix := func(b byte) bool {
					return strings.IndexByte(ap.prefixChars, b) >= 0
				}

				// Windows-style
				// if '/' is a legal prefix char
				// then allow single '/' followed by argument name, followed by an
				// assign char, e.g., ':' e.g., 'test.exe /A:Foo'
				windowsStyle := legalPrefix('/')
				if windowsStyle {
					if legalPrefix(a[0]) {
						return true
					}
				} else {
					// Slash '/' is not a legal prefix char
					// For all other characters, only support long arguments
					// i.e., the argument must start with 2 prefix chars, e.g,
					// '--foo' e,g, './test --foo=Bar -DARG=yes'
					if len(a) > 1 {
						return legalPrefix(a[0]) && legalPrefix(a[1])
					}
				}
			}
			return false
		}

		assignCharPos := strings.Index(arg, ap.assignChars)
		_, finded := ap.argumentMap[arg]
		if !finded && argumentStartsWithPrefixChars(arg) && assignCharPos > 0 {
			// Get the name of the potential option, and check it exists
			optName := arg[0:assignCharPos]
			if _, ok := ap.argumentMap[optName]; !ok {
				// This is the name of an option! Split it into two parts
				arguments = append(arguments, optName, arg[assignCharPos+1:])
				continue
			}
		}
		// If we've fallen through to here, then it's a standard argument
		arguments = append(arguments, arg)
	}
	return arguments
}

func (ap *ArgumentParser) parseArgsInternal(rawArguments []string) {
	arguments := ap.preprocessArguments(rawArguments)
	if ap.programName == "" && len(arguments) > 0 {
		ap.programName = arguments[0]
	}
	end := len(arguments)
	positionalArgumentIdx := 0
	for i := 1; i < end; {
		currentArgument := arguments[i]
		if isPositional(currentArgument, ap.prefixChars) {
			if positionalArgumentIdx == len(ap.positionalArguments) {

				// todo check sub-parsers

				if len(ap.positionalArguments) == 0 {

					// Ask the user if they argument they provided was a typo
					// for some sub-parser,
					// e.g., user provided `git totes` instead of `git notes`
					// todo

					// Ask the user if they meant to use a specific optional argument
					if len(ap.optionalArguments) > 0 {
						for _, opt := range ap.optionalArguments {
							if opt.implicitValue == nil {
								// not a flag, requires a value
								if !opt.isUsed {
									panic(fmt.Sprintf("Zero positional arguments expected, did you mean %s", opt.getUsageFull()))
								}
							}
						}

						panic("Zero positional arguments expected")
					} else {
						panic("Zero positional arguments expected")
					}
				} else {
					panic(fmt.Sprintf("Maximum number of positional arguments exceeded, failed to parse '%s'", currentArgument))
				}
			}

			argument := ap.positionalArguments[positionalArgumentIdx]
			positionalArgumentIdx++

			// Deal with the situation of <positional_arg1>... <positional_arg2>
			// 倒数第二个参数接收不定数量，倒数第一个参数接收一个
			if argument.numArgsRange.getMin() == 1 &&
				argument.numArgsRange.getMax() == math.MaxInt &&
				positionalArgumentIdx != len(ap.positionalArguments) &&
				positionalArgumentIdx+1 == len(ap.positionalArguments) &&
				ap.positionalArguments[positionalArgumentIdx].numArgsRange.getMin() == 1 &&
				ap.positionalArguments[positionalArgumentIdx].numArgsRange.getMax() == 1 {

			}

			step := argument.consume(arguments[i:], "", false)
			i += step
			continue
		}

		argument, ok := ap.argumentMap[currentArgument]
		if ok {
			step := argument.consume(arguments[i+1:], currentArgument, false)
			i += step + 1
		} else if len(currentArgument) > 1 && ap.isValidPrefixChar(currentArgument[0]) && !ap.isValidPrefixChar(currentArgument[1]) {
			// 处理 -alh 这样多个单选项在一起的情况
			i++
			for j := 1; j < len(currentArgument); j++ {
				hypotheticalArg := fmt.Sprintf("-%c", currentArgument[j])
				argument2, ok := ap.argumentMap[hypotheticalArg]
				if ok {
					step := argument2.consume(arguments[i:], currentArgument, false)
					i += step
				} else {
					panic(fmt.Sprintf("Unknown argument: %s", currentArgument))
				}
			}
		} else {
			panic(fmt.Sprintf("Unknown argument: %s", currentArgument))
		}
	}
	ap.isParsed = true
}

func (ap *ArgumentParser) getArgument(name string) *Argument {
	if argument, ok := ap.argumentMap[name]; ok {
		return argument
	}
	if !ap.isValidPrefixChar(name[0]) {
		prefix := ap.getAnyValidPrefixChar()

		// "-" + name
		name = string(prefix) + name
		if argument, ok := ap.argumentMap[name]; ok {
			return argument
		}
		// "--" + name
		name = string(prefix) + name
		if argument, ok := ap.argumentMap[name]; ok {
			return argument
		}
	}
	panic(fmt.Sprintf("No such argument: %s", name))
}

func (ap *ArgumentParser) isValidPrefixChar(c byte) bool {
	return strings.IndexByte(ap.prefixChars, c) >= 0
}

func (ap *ArgumentParser) getAnyValidPrefixChar() byte {
	return ap.prefixChars[0]
}

func (ap *ArgumentParser) indexArgument(argument *Argument) {
	for _, name := range argument.names {
		ap.argumentMap[name] = argument
	}
}

//endregion

//endregion

//region util function

func lookahead(s string) byte {
	if len(s) == 0 {
		return 0
	}
	return s[0]
}

/*
 * decimal-literal:
 *    '0'
 *    nonzero-digit digit-sequence_opt
 *    integer-part fractional-part
 *    fractional-part
 *    integer-part '.' exponent-part_opt
 *    integer-part exponent-part
 *
 * integer-part:
 *    digit-sequence
 *
 * fractional-part:
 *    '.' post-decimal-point
 *
 * post-decimal-point:
 *    digit-sequence exponent-part_opt
 *
 * exponent-part:
 *    'e' post-e
 *    'E' post-e
 *
 * post-e:
 *    sign_opt digit-sequence
 *
 * sign: one of
 *    '+' '-'
 */
func isDecimalLiteral(s string) bool {
	isDigit := func(c byte) bool {
		return c >= '0' && c <= '9'
	}

	// precondition: we have consumed or will consume at least one digit
	// 消费数字字符，返回首位不是数字的字符串
	consumeDigits := func(sd string) string {
		sdLen := len(sd)
		start := sdLen
		for i := 0; i < sdLen; i++ {
			if !isDigit(sd[i]) {
				start = i
				break
			}
		}
		return sd[start:sdLen]
	}

	switch lookahead(s) {
	case '0':
		{
			s = s[1:]
			if len(s) == 0 {
				// s is '0'
				return true
			}
			goto integerPart
		}
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		{
			s = consumeDigits(s)
			if len(s) == 0 {
				// s is integer
				return true
			}
			goto integerPartConsumed
		}
	case '.':
		s = s[1:]
		goto postDecimalPoint
	default:
		return false
	}

integerPart:
	s = consumeDigits(s)
integerPartConsumed:
	switch lookahead(s) {
	case '.':
		{
			s = s[1:]
			if isDigit(lookahead(s)) {
				goto postDecimalPoint
			} else {
				goto exponentPartOpt
			}
		}
	case 'e', 'E':
		{
			s = s[1:]
			goto postE
		}
	default:
		return false
	}

postDecimalPoint:
	if isDigit(lookahead(s)) {
		s = consumeDigits(s)
		goto exponentPartOpt
	}
	return false

exponentPartOpt:
	switch lookahead(s) {
	case 0:
		return true
	case 'e', 'E':
		s = s[1:]
		goto postE
	default:
		return false
	}

postE:
	switch lookahead(s) {
	case '-', '+':
		s = s[1:]
	}
	if isDigit(lookahead(s)) {
		s = consumeDigits(s)
		return len(s) == 0
	}
	return false
}

func isPositional(name, prefixChars string) bool {
	if len(name) == 0 {
		return true
	}
	if strings.IndexByte(prefixChars, name[0]) >= 0 {
		name = name[1:]
		if len(name) == 0 {
			return true
		}
		return isDecimalLiteral(name)
	}
	return true
}

func isOptional(name, prefixChars string) bool {
	return !isPositional(name, prefixChars)
}

//endregion
