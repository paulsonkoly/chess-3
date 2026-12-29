package tuning

import (
	"fmt"
	"io"
	"iter"
	"math"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/eval"
)

var scorePairType = reflect.TypeOf(chess.ScorePair{})

// Vector represents the set of float64 values in a multi dimensional vector.
type Vector struct {
	data []float64
}

// VectorFromSlice constructs a new Vector from data. Array length is not checked.
func VectorFromSlice(data []float64) Vector { return Vector{data: data} }

// NullVector returns a Vector where all elements are set to 0.
func NullVector(targets []string) Vector { return EngineRep{}.ToVector(targets) }

// VectorToSlice returns the elements of a vector. It returns the underlying
// slice, so modifying the slice elements will be reflected in the vector.
func (v Vector) VectorToSlice() []float64 { return v.data }

// Add adds other to v.
func (v *Vector) Add(other Vector) { v.Combine(other, func(v, o float64) float64 { return v + o }) }

// Sub subtracts other from v.
func (v *Vector) Sub(other Vector) { v.Combine(other, func(v, o float64) float64 { return v - o }) }

// DivConst divides v by the constant c element wise.
func (v *Vector) DivConst(c float64) { v.Modify(func(v float64) float64 { return v / c }) }

// Map maps mod element wise on v and returns a new vector with the mapped elements.
func (v Vector) Map(mod func(float64) float64) Vector {
	new := Vector{data: slices.Clone(v.data)}
	new.Modify(mod)
	return new
}

// Modify applies the function mod on v element wise.
func (v *Vector) Modify(mod func(float64) float64) {
	for i := range v.data {
		v.data[i] = mod(v.data[i])
	}
}

// Combine modifies v by zipping it with other and replacing the elements with
// the result of comb(vE, otherE).
func (v *Vector) Combine(other Vector, comb func(float64, float64) float64) {
	for i, e := range v.data {
		v.data[i] = comb(e, other.data[i])
	}
}

// EngineRep is the engine eval structure representation of all known
// coefficients (including the ones that are not tuned). In the tuner build
// (tag "tuner") the engine CoeffSet is backed by float64 scores and ScorePair
// values are two independent lanes, flattened as [MG, EG].
type EngineRep eval.CoeffSet

// EngineCoeffs loads the engine stored coeffs.
func EngineCoeffs() EngineRep {
	return EngineRep(eval.Coefficients)
}

// ToVector converts e to a vector extracting the tuned coefficients pointed by targets.
func (e EngineRep) ToVector(targets []string) Vector {
	result := Vector{data: make([]float64, 0)}

	unWrap := eval.CoeffSet(e)
	structV := reflect.ValueOf(unWrap)
	structT := reflect.TypeOf(unWrap)

	for i := range structT.NumField() {
		if slices.Contains(targets, structT.Field(i).Name) {
			floats := getFieldFloats(structV.Field(i))

			result.data = append(result.data, floats...)
		}
	}

	return result
}

func getFieldFloats(v reflect.Value) []float64 {
	switch v.Kind() {

	case reflect.Float64:
		return []float64{v.Float()}

	case reflect.Array:
		floats := make([]float64, 0)
		for i := range v.Len() {
			sub := getFieldFloats(v.Index(i))
			floats = append(floats, sub...)
		}

		return floats

	case reflect.Struct:
		if v.Type() != scorePairType {
			panic(fmt.Sprintf("invalid struct type %v", v.Type()))
		}
		floats := make([]float64, 0, v.NumField())
		for i := range v.NumField() {
			floats = append(floats, getFieldFloats(v.Field(i))...)
		}
		return floats

	default:
		panic(fmt.Sprintf("invalid kind %v", v.Kind()))
	}
}

// SetVector injects the values from v into e based on the tuned coefficients
// pointed by targets.
func (e *EngineRep) SetVector(v Vector, targets []string) {
	unWrap := (*eval.CoeffSet)(e)
	structV := reflect.ValueOf(unWrap).Elem()
	structT := reflect.TypeOf(unWrap).Elem()
	floats := v.data

	for i := range structT.NumField() {
		if slices.Contains(targets, structT.Field(i).Name) {
			numUsed := setFieldFloats(structV.Field(i), floats)

			floats = floats[numUsed:]
		}
	}
}

func setFieldFloats(dst reflect.Value, floats []float64) int {
	switch dst.Kind() {
	case reflect.Array:
		if dst.Len() > len(floats) {
			panic(fmt.Sprintf("array length mismatch %d != %d", len(floats), dst.Len()))
		}

		numUsed := 0
		for i := range dst.Len() {
			rec := setFieldFloats(dst.Index(i), floats)

			floats = floats[rec:]
			numUsed += rec
		}
		return numUsed

	case reflect.Struct:
		if dst.Type() != scorePairType {
			panic(fmt.Sprintf("invalid struct type %v", dst.Type()))
		}
		if dst.NumField() > len(floats) {
			panic(fmt.Sprintf("struct length mismatch %d != %d", len(floats), dst.NumField()))
		}
		numUsed := 0
		for i := range dst.NumField() {
			rec := setFieldFloats(dst.Field(i), floats)
			floats = floats[rec:]
			numUsed += rec
		}
		return numUsed

	case reflect.Float64:
		if len(floats) < 1 {
			panic("array empty")
		}
		dst.SetFloat(floats[0])

		return 1

	default:
		panic(fmt.Sprintf("invalid kind %v", dst.Kind()))
	}
}

// Save saves e in the output stream out, with the header information
// containing fn, epoch and mse.
func (e *EngineRep) Save(out io.Writer, fn string, epoch int, mse float64) error {
	b := strings.Builder{}

	b.WriteString("package eval\n\n")
	b.WriteString("// this file is autogenerated by chess-3/tools/tuner\n")
	fmt.Fprintf(&b, "// epoch: %d, mse: %f %s\n", epoch, mse, path.Base(fn))
	fmt.Fprintf(&b, "// %v\n\n", time.Now())

	b.WriteString("import (\n")
	b.WriteString("	. \"github.com/paulsonkoly/chess-3/chess\"\n")
	b.WriteString(")\n\n")

	b.WriteString("//nolint:goimports,gofmt,lll\n")

	b.WriteString("var Coefficients = CoeffSet{\n")
	unWrap := eval.CoeffSet(*e)
	structV := reflect.ValueOf(unWrap)
	structT := reflect.TypeOf(unWrap)

	for i := range structT.NumField() {
		fieldType := structT.Field(i).Type
		typ := ""
		if fieldType.Kind() == reflect.Array && fieldType != scorePairType {
			// Strip the package qualifier from the reflected type; the
			// generated file dot-imports the chess package.
			typ = strings.ReplaceAll(fieldType.String(), "chess.", "")
		}
		fmt.Fprintf(&b, "%s: %s", structT.Field(i).Name, typ)
		writeField(&b, structV.Field(i), 0)
		b.WriteString(",\n")
	}
	b.WriteString("}\n")

	_, err := out.Write([]byte(b.String()))
	return err
}

// RoundCoeff returns the integer value a coefficient is written as in the
// generated engine coefficients file.
func RoundCoeff(f float64) int { return int(math.Round(f)) }

func writeField(b *strings.Builder, v reflect.Value, indent int) {
	if v.Type() == scorePairType {
		fmt.Fprintf(b, "S(%d, %d)", RoundCoeff(v.Field(0).Float()), RoundCoeff(v.Field(1).Float()))
		return
	}

	switch v.Kind() {

	case reflect.Array:

		switch {

		case v.Len()%8 == 0: // assume some form of square table (PSqT)
			b.WriteString("{\n")
			newLine := ""
			for i := range v.Len() / 8 {
				fmt.Fprintf(b, "%s%s", newLine, align(indent+1))
				comma := ""
				for j := range 8 {
					e := v.Index(i*8 + j)
					b.WriteString(comma)
					writeField(b, e, indent+1)
					comma = ", "
				}
				newLine = ",\n"
			}
			fmt.Fprintf(b, ",\n%s}", align(indent))

		case v.Index(0).Kind() == reflect.Array: // if the first elem is an array
			b.WriteString("{")
			comma := ""
			fmt.Fprint(b, align(indent))
			for i := range v.Len() {
				fmt.Fprintf(b, "%s\n%s", comma, align(indent+1))
				writeField(b, v.Index(i), indent+1)
				comma = ","
			}
			fmt.Fprintf(b, ",\n%s}", align(indent))

		default: // one line array

			b.WriteString("{ ")
			comma := ""
			for i := range v.Len() {

				fmt.Fprintf(b, "%s", comma)
				writeField(b, v.Index(i), indent+1)
				comma = ", "
			}
			b.WriteString("}")
		}

	case reflect.Float64:
		fmt.Fprintf(b, "%4d", RoundCoeff(v.Float()))

	default:
		panic("unexpected kind " + v.Kind().String())
	}
}

func align(indent int) string {
	return strings.Repeat("\t", indent)
}

// TunedParams yields a sequential index and a pointer to each tuned parameter
// in e. Tuned params are selected by targets.
func (e *EngineRep) TunedParams(targets []string) iter.Seq2[int, *float64] {
	unWrap := (*eval.CoeffSet)(e)
	structV := reflect.ValueOf(unWrap).Elem()
	structT := reflect.TypeOf(unWrap).Elem()
	cnt := 0

	return func(yield func(int, *float64) bool) {
		for i := range structT.NumField() {
			if slices.Contains(targets, structT.Field(i).Name) {
				if !yieldFields(yield, &cnt, structV.Field(i)) {
					return
				}
			}
		}
	}
}

func yieldFields(yield func(int, *float64) bool, cnt *int, v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if !yieldFields(yield, cnt, v.Index(i)) {
				return false
			}
		}

	case reflect.Struct:
		if v.Type() != scorePairType {
			panic(fmt.Sprintf("invalid struct type %v", v.Type()))
		}
		for i := range v.NumField() {
			if !yieldFields(yield, cnt, v.Field(i)) {
				return false
			}
		}

	case reflect.Float64:
		// The coefficient fields are chess.Score, a defined type with
		// float64 underlying type in the tuner build, so the pointer
		// conversion is sound.
		ptr := (*float64)(v.Addr().UnsafePointer())
		if !yield(*cnt, ptr) {
			return false
		}
		*cnt++

	default:
		panic("unexpected kind " + v.Kind().String())
	}
	return true
}

// TunedPtrs returns pointers to the tuned parameters in the same order as
// TunedParams.
func (e *EngineRep) TunedPtrs(targets []string) []*float64 {
	var out []*float64
	for _, p := range e.TunedParams(targets) {
		out = append(out, p)
	}
	return out
}

// GlobalToTuned maps global coeff ids (CoeffSet struct field order, row-major,
// which is the touch id space) to indices in the tuned vector/ptr slice for
// targets. The tuned index order matches ToVector/SetVector/TunedParams (struct
// field order filtered by target membership), not the order of targets itself.
// Coeffs not present in targets map to -1.
func GlobalToTuned(targets []string) []int {
	structT := reflect.TypeOf(eval.CoeffSet{})
	targetSet := make(map[string]bool, len(targets))
	for _, name := range targets {
		if _, ok := structT.FieldByName(name); !ok {
			panic(fmt.Sprintf("unknown target %q", name))
		}
		targetSet[name] = true
	}

	// total global coeffs in struct order
	total := 0
	for i := 0; i < structT.NumField(); i++ {
		total += flatLen(structT.Field(i).Type)
	}
	m := make([]int, total)
	for i := range m {
		m[i] = -1
	}
	g := 0
	tuned := 0
	for i := 0; i < structT.NumField(); i++ {
		f := structT.Field(i)
		sz := flatLen(f.Type)
		if targetSet[f.Name] {
			for j := 0; j < sz; j++ {
				m[g+j] = tuned + j
			}
			tuned += sz
		}
		g += sz
	}
	return m
}

func flatLen(t reflect.Type) int {
	switch t.Kind() {
	case reflect.Array:
		return t.Len() * flatLen(t.Elem())
	case reflect.Struct:
		total := 0
		for i := range t.NumField() {
			total += flatLen(t.Field(i).Type)
		}
		return total
	case reflect.Float64:
		return 1
	default:
		panic(fmt.Sprintf("unexpected kind %v", t.Kind()))
	}
}
