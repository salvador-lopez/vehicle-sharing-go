package pki

// Mocks of interfaces declared in other packages. Interfaces declared in this package
// keep their go:generate directive next to their declaration.

//go:generate mockgen -destination=mock/signer_mock.go -package=mock crypto Signer
