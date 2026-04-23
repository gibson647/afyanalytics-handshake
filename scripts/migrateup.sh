#!/bin/bash

if [ -f .env ]; then
    source .env
fi

goose -dir sql/schemas sqlite3 data/afya.db up