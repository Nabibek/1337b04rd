build:
	docker build -t my-app .


run:
	docker run -p 3000:3000 my-app

config:
	git config --global user.name alseitkad
	git config --global user.email alisherseitkadyr@gmail.com

push:
	@if [ -z "$(m)" ]; then \
		echo "❌ Please provide a commit message: make push m='Your message here'"; \
	else \
		git add . && git commit -m "$(m)" && git push; \
	fi