package pkg

import "testing"

func TestInt2String(t *testing.T) {
	type args struct {
		seq uint64
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "0", args: args{seq: 0}, want: "0"},
		{name: "62", args: args{seq: 62}, want: "10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Int2String(tt.args.seq); got != tt.want {
				t.Errorf("Int2String() = %v, want %v", got, tt.want)
			}
		})
	}
}
func TestString2Int(t *testing.T) {

	tests := []struct {
		name string
		s    string
		want uint64
	}{
		{name: "0", s: "0", want: 0},
		{name: "10", s: "10", want: 62},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := String2Int(tt.s); got != tt.want {
				t.Errorf("Int2String() = %v, want %v", got, tt.want)
			}
		})
	}
}
