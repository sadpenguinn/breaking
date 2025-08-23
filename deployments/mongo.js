db = db.getSiblingDB('breaking');
db.createUser(
    {
        user: "admin",
        pwd: "password123",
        roles: [
            {
                role: "readWrite",
                db: "breaking"
            }
        ]
    }
);
db.createCollection('feed');