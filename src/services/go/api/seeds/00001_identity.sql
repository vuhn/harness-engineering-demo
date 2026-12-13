-- +goose Up
-- Demo accounts. Every password is "demo-password": local use only.
INSERT INTO users (id, username, display_name, password_hash) VALUES
    ('00000001-0000-4000-8000-000000000001', 'admin', 'Admin', '$argon2id$v=19$m=65536,t=3,p=2$eELOEAfGBgheZAqXNj4ttw$IjfAIkmlgwmbjeiboCrnIKNExT0DvKIQgXLd6vCTIH8'),
    ('00000001-0000-4000-8000-000000000002', 'alice', 'Alice', '$argon2id$v=19$m=65536,t=3,p=2$aXk/Gf9sJQ53G9PXinwdDw$gdlmgjDidOyvY9OBDDjFNXGf3+TYsE1cMQJ2hDsAmp0'),
    ('00000001-0000-4000-8000-000000000003', 'bob', 'Bob', '$argon2id$v=19$m=65536,t=3,p=2$6DGqmc7QP0cTh338QaVtVQ$pSnqhy5excaTb19LEqtwXvNlRywiOkbqTKW87gYc7I8'),
    ('00000001-0000-4000-8000-000000000004', 'carol', 'Carol', '$argon2id$v=19$m=65536,t=3,p=2$NTuCJAi4liyoMPbwSuY7Mw$jyRjlJE9JpZHT+JDIZQY6rI//D+nfUFCo8kZLdpFj1M'),
    ('00000001-0000-4000-8000-000000000005', 'david', 'David', '$argon2id$v=19$m=65536,t=3,p=2$F5ivvzDLk+xi+7y3+BMggQ$LUziQp/ufgQ3WUNOqU7A07PewtIIhNncPSnqEL40gtA'),
    ('00000001-0000-4000-8000-000000000006', 'emma', 'Emma', '$argon2id$v=19$m=65536,t=3,p=2$BNcx7ruBEEW3kaj3alTuJw$CMazjnvbA/mFeYUc5XcPdYUGsoJtHgaNuGTaIpm1Lv8'),
    ('00000001-0000-4000-8000-000000000007', 'frank', 'Frank', '$argon2id$v=19$m=65536,t=3,p=2$T6vjFg6fAM678gIDjrRWrw$vuj6Vw08iqufENTciSMwvZs4ZXeG6cW8AHS2q/+lgns'),
    ('00000001-0000-4000-8000-000000000008', 'grace', 'Grace', '$argon2id$v=19$m=65536,t=3,p=2$GykC8Od81qH1xosXp12UrA$/fxrUiPCbtmiE2cCIv8NLF53CFWfK07z0l/uQHX9tOY'),
    ('00000001-0000-4000-8000-000000000009', 'henry', 'Henry', '$argon2id$v=19$m=65536,t=3,p=2$uNx3dejLrdz3T5yNR3ij5w$16FOd3nok3MokJ9VCX0UOBwY9WwvNb1A3s7hFovARpo'),
    ('00000001-0000-4000-8000-00000000000a', 'irene', 'Irene', '$argon2id$v=19$m=65536,t=3,p=2$Tk76idluC0ixrrtWGCjLwg$f61VKs5v8GaVuLEgbZquTcenZWqQlUiRFdjv5A9EXfo'),
    ('00000001-0000-4000-8000-00000000000b', 'jack', 'Jack', '$argon2id$v=19$m=65536,t=3,p=2$KAr6M2qJbUfMkcRJ17JLfA$F9E+lCjdIqKywrXi72CctgBCOin2TujJCkgzAqwBkgk'),
    ('00000001-0000-4000-8000-00000000000c', 'kate', 'Kate', '$argon2id$v=19$m=65536,t=3,p=2$wZQuk+BYPZJZ5bv72fPZ2A$EoiwIRYrJDMMI7qvIAN4l7kpmw+/KToABo1xX+1GsRw'),
    ('00000001-0000-4000-8000-00000000000d', 'liam', 'Liam', '$argon2id$v=19$m=65536,t=3,p=2$OiXxRCWS24Q1tWbw+AJbyQ$qqL/TTPr7+rLzl+DKhHD1AV3m/UyDSEMjOfnoYKJbEc')
ON CONFLICT DO NOTHING;

INSERT INTO platform_admins (user_id) VALUES
    ('00000001-0000-4000-8000-000000000001')
ON CONFLICT DO NOTHING;
