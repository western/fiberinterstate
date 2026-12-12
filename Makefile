

TOPDIR=$(PWD)


fmt:
	find -type f -iname "*.go" -exec go fmt {} \;

