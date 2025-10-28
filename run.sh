#!/bin/bash

docker image build -f Dockerfile -t my-forum .

docker run -v "$(pwd)"/data:/app/data -p 8080:8080 --detach --name dockerize my-forum
