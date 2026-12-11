package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	listL = []int{1, 2, 6}
	listR = []int{1, 2, 2, 2, 2, 4, 5, 6, 6}
)

func TestGetRigthAppearancesWithMultipleAppearances(t *testing.T) {
	l := 2
	indexR := 1

	appearances := getRightAppearances(l, indexR, listR, 0)
	assert.Equal(t, 4, appearances)
}

func TestGetRigthAppearancesWithOneAppearance(t *testing.T) {
	l := 1
	indexR := 0

	appearances := getRightAppearances(l, indexR, listR, 0)
	assert.Equal(t, 1, appearances)
}

func TestGetRigthAppearancesWithEndOfListReached(t *testing.T) {
	l := 6
	indexR := 7

	appearances := getRightAppearances(l, indexR, listR, 0)
	assert.Equal(t, 2, appearances)
}

func TestGetRigthAppearancesWithNeedingToSkipRightValues(t *testing.T) {
	l := 6
	indexR := 5

	appearances := getRightAppearances(l, indexR, listR, 0)
	assert.Equal(t, 2, appearances)
}
