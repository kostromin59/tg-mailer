FROM ubuntu:24.04

# Setup
RUN apt-get update
RUN apt-get install -y make git zlib1g-dev libssl-dev gperf php-cli cmake clang-18 libc++-18-dev libc++abi-18-dev

# Install tdlib
WORKDIR /td
RUN git clone https://github.com/tdlib/td.git .

RUN rm -rf build && mkdir build
WORKDIR /td/build

RUN CXXFLAGS="-stdlib=libc++" CC=/usr/bin/clang-18 CXX=/usr/bin/clang++-18 cmake -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX:PATH=/usr/local ..
RUN cmake --build . --target install
