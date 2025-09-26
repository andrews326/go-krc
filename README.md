# Docker composer up command
   docker compose -f scripts/docker-compose.yml up -d 

# Docker Composer up Command with detahced mode
   docker compose -f scripts/docker-compose.yml down

# Cassandra Table Migration Command
    docker exec -it cassandra cqlsh -f /init_add_page.cql

# The first command transfers the migration file into the container.    
  docker cp scripts/init_add_page.cql cassandra:/init_add_page.cql

# Create Kafka Topic inside the Container
  docker exec -it kafka kafka-topics --bootstrap-server localhost:9092   --create --topic events --partitions 3 --replication-factor 1  

# list the kafka topics command
  docker exec -it kafka kafka-topics --bootstrap-server localhost:9092 --list  

# Redis Ping Command 
  redis-cli -h localhost -p 6379 ping 

# To go cqls shell
  docker exec -it cassandra cqlsh  


  docker container prune 