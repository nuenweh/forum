-- INSERT INTO "table" VALUES('CREATE TABLE sqlite_sequence(name,seq)');
-- INSERT INTO "table" VALUES(replace('CREATE TABLE users ( id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\n			name text NOT NULL UNIQUE COLLATE NOCASE,\n			email text NOT NULL UNIQUE COLLATE NOCASE,\n			password text NOT NULL )','\n',char(10)));
-- INSERT INTO "table" VALUES(replace('CREATE TABLE posts ( id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\n			title text,\n			body text,\n			parent_id INTEGER,\n			posted_by INTEGER NOT NULL,\n			posted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,\n			FOREIGN KEY (posted_by) REFERENCES users(id) ON DELETE CASCADE )','\n',char(10)));
-- INSERT INTO "table" VALUES(replace('CREATE TABLE post_reactions ( user_id INTEGER NOT NULL,\n			post_id INTEGER NOT NULL,\n			is_dislike    BOOLEAN NOT NULL,\n			PRIMARY KEY (user_id, post_id),\n			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,\n			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE )','\n',char(10)));
-- INSERT INTO "table" VALUES(replace('CREATE TABLE tags ( id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,\n			name text NOT NULL UNIQUE COLLATE NOCASE )','\n',char(10)));
-- INSERT INTO "table" VALUES(replace('CREATE TABLE post_tags ( post_id INTEGER NOT NULL,\n			tag_id INTEGER NOT NULL,\n			PRIMARY KEY (post_id, tag_id),\n			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,\n			FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE )','\n',char(10)));
-- INSERT INTO "table" VALUES(replace('CREATE TABLE sessions ( user_id INTEGER NOT NULL,\n			token TEXT NOT NULL UNIQUE,\n			expires_at DATETIME NOT NULL,\n			PRIMARY KEY (user_id),\n			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE )','\n',char(10)));
PRAGMA foreign_keys = OFF;

BEGIN TRANSACTION;

CREATE TABLE users (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name text NOT NULL UNIQUE COLLATE NOCASE,
    email text NOT NULL UNIQUE COLLATE NOCASE,
    password text NOT NULL
);

INSERT INTO
    users
VALUES (
        1,
        'akimka',
        'akimka@mail.com',
        '$2a$10$0P2EdNIVoODoXDcf9PalieyN4AbrTlj.a8ZakLwNsH/kHgQY86V4m'
    );

INSERT INTO
    users
VALUES (
        2,
        'ansar24',
        'ansar24@gmail.com',
        '$2a$10$IZVi0liuHWNWrLDdyTkzCe5SAyoWA7vy7JRkO9DEPlH38nU/ZaKde'
    );

CREATE TABLE posts (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    title text,
    body text,
    parent_id INTEGER,
    posted_by INTEGER NOT NULL,
    posted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (posted_by) REFERENCES users (id) ON DELETE CASCADE
);

INSERT INTO
    posts
VALUES (
        1,
        'I put my money where my mouth is and bought a 2025 Tacoma with a stickshift',
        replace (
                'Here on Reddit we like to complain about how no one makes a manual transmission anymore, or how manufacturers don’t listen to what we want. Then, we go and complain about the thing whenever they do listen. It’s the reddit way.\n\nI was posting about buying a Tacoma awhile back. Commenters were telling me “what do you even need a truck for?” and “what - so you can go to Home Depot once a year?” Then, other commenters were saying how terrible the manual transmission is in this truck and that I should just consider an automatic for off-roading.\n\nI assume these same people would also give a snarky “I knew Toyota would kill off the manual Tacoma because they are out of touch with consumers” if and when that ever happens.\n\nI find myself fortunate enough to be in a position to retire my GTI into the role of weekend project, and wanted to own a truck. I’ve never owned a truck. We don’t get enough time on this spinning rock, and I don’t want to reach my final spin with any regrets - so I bought a truck.\n\nAnd guess what? It drives like a truck.\n\nI’m not shifting the gears like I’m Vin Diesel in a 9-minute drag race sequence. It’s a truck. The throw is long. The clutch is light. It’s a truck. But god damnit, I am shifting gears for myself like the caveman that I choose to be. And thank you, Toyota, for not giving in and dropping the manual transmission from the last pickup truck to offer one. And I did my part and bought one.\n\nYou’re welcome. 😎\n\nEDIT: apparently my attempt to spark conversation and be slightly entertaining while doing so is flying over peoples’ heads, and instead I am seeking external validation for something.',
                '\n',
                char(10)
            ),
            NULL,
            1,
            '2025-10-27 15:51:42'
    );

INSERT INTO
    posts
VALUES (
        2,
        'AutotopNL hitting 321 km/h in a Carrera GT on the Autobahn',
        replace (
                'https://youtu.be/_6838nKTsTM\n\nAbsolutely massive balls of steel to go 321 km/h on your first ever drive in a Carrera GT given it''s reputation.........................................................',
                '\n',
                char(10)
            ),
            NULL,
            2,
            '2025-10-27 15:53:05'
    );

INSERT INTO
    posts
VALUES (
        3,
        'Anyone else ever had this issue?',
        replace (
                'So I''m still small with my business and I''m trying to scale and improve my life. Have any of you ever wanted to distance yourself from a group you been in for a while?\n\nLong story short the group is OK. The problem I have with them is that many of them are against making money, capitalism, and some of the members are very selfish only talking to those who they can get something from and every conversation with them revolves around them and what they need/want and the rest of the group is OK with that but not me. They make mods and the make it for free and I make both mods and gaming assets to sell to game developers. Most of them don''t have the skills I got and the one that does rarely ever responds to anyone as they are also busy trying to make money.\n\nThe selfish part really bothers me as for a long time in my life I been used by many people and people never so much as to even try to return the favor in your time of need. So I did some soul searching and found out why I attract such people. I want nothing to do with users online and offline.\n\nI always wanted to work in the gaming and 3d industry and my skills allow me to do just that\n\nI want to find like minded people who are trying to grow, challenge themselves, and are supportive. I understand that all people are selfish to an degree but there are those who are willing to help others and there are those who are only out for themselves. I want to be in a group of people who help others and have a growth mind set.\n\nEver since I started this journey I keep thinking of things from a business prospective. Does anyone else have this problem?',
                '\n',
                char(10)
            ),
            NULL,
            1,
            '2025-10-27 15:57:02'
    );

INSERT INTO
    posts
VALUES (
        4,
        'Is it worth continuing my cycling prints business?',
        replace (
                'Hey there! A bit tough one for me personally, but I need to face the music.\n\nFirst of all, this is not self-promotion, and I’m not looking for "pity" orders, etc. I’m just trying to get your honest thoughts on my business, bikeart, bike novelty products, and whether it’s worth keeping my brand alive. \n\nFor the past six years, I’ve been running an online service, Stand Out Bikes, where I illustrate people’s bikes. I noticed that many people enjoy having custom artwork of their pets or cars, so I thought, why not do the same for bikes? As I knew that we riders can be obsessed with our bikes, and many would love to have their bikes turned into an artwork illustration, and as wall decor for workshops, mancaves, offices, or bedrooms. After posting a few initial designs, I got some great attention here on Reddit and Instagram, and messages from people asking to draw their bike started to roll in. Also, the timing was perfect. Covid hit, and more people than ever started buying and riding bikes, browsing social media, and online shopping. Commissions and orders were rolling in, my Instagram blew up, as my bike illustration posts were getting thousands of likes. Things were looking good. \n\nUntil 2023, I noticed a drop in commission inquiries. Same time, I started hearing that the whole bike industry is struggling. Even though I stayed active on social media and came up with new designs and products, things never felt as busy as before. I didn''t know why at the time, but as life went back to normal after covid, people again had options on where to spend their money. Bikes got left to collect dust, and my business slowed down too.',
                '\n',
                char(10)
            ),
            NULL,
            2,
            '2025-10-27 15:59:46'
    );

INSERT INTO
    posts
VALUES (
        5,
        'Why do authors not use quotation marks around dialogue?',
        replace (
                'I know Sally Rooney is known for this and I’ve read a book of hers (mildly enjoyed it), but I just started another book, scifi, that does the same thing\n\nI think it’s so needlessly confusing?? Why would anyone do it on purpose?\n\nI’m seriously considering not reading this book just because the lack of punctuation really bothers me. (It’s The Other Valley if anyone is curious - or has read it and has opinions to share)',
                '\n',
                char(10)
            ),
            NULL,
            1,
            '2025-10-28 09:14:29'
    );

INSERT INTO
    posts
VALUES (
        6,
        '',
        'Never read Rooney but McCarthy does it because he doesn''t like to "blot the page up with those weird little marks"',
        5,
        1,
        '2025-10-28 09:16:08'
    );

CREATE TABLE post_reactions (
    user_id INTEGER NOT NULL,
    post_id INTEGER NOT NULL,
    is_dislike BOOLEAN NOT NULL,
    PRIMARY KEY (user_id, post_id),
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE
);

INSERT INTO post_reactions VALUES (2, 1, 1);

INSERT INTO post_reactions VALUES (1, 2, 0);

INSERT INTO post_reactions VALUES (2, 2, 0);

INSERT INTO post_reactions VALUES (2, 4, 1);

INSERT INTO post_reactions VALUES (1, 3, 0);

INSERT INTO post_reactions VALUES (1, 4, 1);

INSERT INTO post_reactions VALUES (1, 5, 0);

CREATE TABLE tags (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name text NOT NULL UNIQUE COLLATE NOCASE
);

INSERT INTO tags VALUES (1, 'cars');

INSERT INTO tags VALUES (2, 'cycling');

INSERT INTO tags VALUES (3, 'business');

INSERT INTO tags VALUES (4, 'books');

INSERT INTO tags VALUES (6, 'technology');

CREATE TABLE post_tags (
    post_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, tag_id),
    FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE
);

INSERT INTO post_tags VALUES (1, 1);

INSERT INTO post_tags VALUES (1, 6);

INSERT INTO post_tags VALUES (2, 1);

INSERT INTO post_tags VALUES (3, 3);

INSERT INTO post_tags VALUES (4, 2);

INSERT INTO post_tags VALUES (4, 3);

INSERT INTO post_tags VALUES (5, 4);

CREATE TABLE sessions (
    user_id INTEGER NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expires_at DATETIME NOT NULL,
    PRIMARY KEY (user_id),
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

DELETE FROM sqlite_sequence;

INSERT INTO sqlite_sequence VALUES ('tags', 6);

INSERT INTO sqlite_sequence VALUES ('users', 2);

INSERT INTO sqlite_sequence VALUES ('posts', 6);

COMMIT;