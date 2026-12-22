package jsonschematest

// Mocks of interfaces declared in other packages.

//go:generate mockgen -destination=mock/testing_t_mock.go -package=mock github.com/stretchr/testify/require TestingT
