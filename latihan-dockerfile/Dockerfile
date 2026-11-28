FROM alpine:3.20
WORKDIR /app
COPY pesan.txt /app/pesan.txt
RUN echo "langkah pertama" > /app/info.txt
CMD ["cat", "/app/info.txt", "/app/pesan.txt"]