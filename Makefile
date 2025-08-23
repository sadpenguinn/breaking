env-up:
	docker-compose -f ./deployments/docker-compose.yaml up -d

env-up-force:
	docker-compose -f ./deployments/docker-compose.yaml up --build -d

env-down:
	docker-compose -f ./deployments/docker-compose.yaml down

deploy:
	ansible-playbook -i deployments/inventory.ini deployments/deploy.yaml