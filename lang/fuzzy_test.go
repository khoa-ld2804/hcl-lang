package lang

import "testing"

func TestFuzzyMatch(t *testing.T) {
	for _, c := range []struct {
		name, typed string
		want        bool
	}{
		{"aws_sqs_queue", "", true},
		{"aws_sqs_queue", "aws_sqs", true},
		{"aws_sqs_queue", "awssqs", true},
		{"aws_sqs_queue", "sqsq", false},
		{"aws_sqs_queue", "awsq", true},
		{"aws_sqs_queue", "sqa", false},
		{"aws_sqs_queue", "aws_sqs_queues", false},
		{"var.region", "var.rgn", true},
		{"aws_vpc.main.region", "var.rgn", false},
		{"count", "Count", false},
	} {
		if got := FuzzyMatch(c.name, c.typed); got != c.want {
			t.Errorf("FuzzyMatch(%q, %q) = %v, want %v", c.name, c.typed, got, c.want)
		}
	}
}
