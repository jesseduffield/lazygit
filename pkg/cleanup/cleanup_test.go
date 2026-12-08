package cleanup

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunRunsCleanupsOnce(t *testing.T) {
	order := []string{}
	OnTermination(func() { order = append(order, "first") })
	OnTermination(func() { order = append(order, "second") })

	Run()
	Run()

	assert.Equal(t, []string{"second", "first"}, order)
}
