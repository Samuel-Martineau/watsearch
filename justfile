default:
    @just --list

build:
    go build 

dev:
    air -- --addr localhost:1234 --pretty --verbose -1