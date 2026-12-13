-- +goose Up

INSERT INTO users (username, password_hash) VALUES
    ('demo',  '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('alice', '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('bob',   '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('carol', '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('dave',  '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('erin',  '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('frank', '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('grace', '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('heidi', '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W'),
    ('ivan',  '$2a$10$23.V1XUPQo5fENCl5o370eBazMCDk.8OUOxZR3W8oUHyB9W1NXl2W');

INSERT INTO profiles (user_id, codeforces_handle, target_rating, bio)
SELECT u.id, v.handle, v.target, v.bio
FROM (VALUES
    ('demo',  'demo_cf',  1600, 'Demo account, log in with demo / password123'),
    ('alice', 'alice_cf', 1900, 'Loves graphs'),
    ('bob',   'bob_cf',   1400, 'Back to cp after a break'),
    ('carol', 'carol_cf', 2100, 'Training for ICPC regionals'),
    ('dave',  'dave_cf',  1200, 'Just started'),
    ('erin',  'erin_cf',  1700, 'Math problems only'),
    ('frank', 'frank_cf', NULL, ''),
    ('grace', 'grace_cf', 2400, 'Div 1 or nothing'),
    ('heidi', 'heidi_cf', 1500, 'Solving one problem a day'),
    ('ivan',  'ivan_cf',  1800, 'Greedy enjoyer')
) AS v (username, handle, target, bio)
JOIN users u ON u.username = v.username;

INSERT INTO tags (name, description) VALUES
    ('math',            'Number theory, formulas, parity'),
    ('brute force',     'Try all options, small constraints'),
    ('strings',         'String processing'),
    ('greedy',          'Take the locally best choice'),
    ('dp',              'Dynamic programming'),
    ('implementation',  'Just code what the statement says'),
    ('sortings',        'Sort first, then the answer is easy'),
    ('binary search',   'Search on the answer or in a sorted array'),
    ('data structures', 'Prefix sums, stacks, segment trees ...'),
    ('two pointers',    'Two indexes moving over an array'),
    ('graphs',          'BFS, DFS, shortest paths'),
    ('number theory',   'Divisors, primes, gcd');

INSERT INTO problems (user_id, external_id, title, rating, status, notes)
SELECT u.id, v.external_id, v.title, v.rating, v.status, v.notes
FROM (VALUES
    ( 1, 'demo',  '4A',   'Watermelon',           800,  'solved',    'Even and > 2 is the whole trick.'),
    ( 2, 'demo',  '71A',  'Way Too Long Words',   800,  'solved',    ''),
    ( 3, 'demo',  '231A', 'Team',                 800,  'solved',    ''),
    ( 4, 'demo',  '50A',  'Domino piling',        800,  'solved',    'Area / 2, no need to place anything.'),
    ( 5, 'demo',  '580A', 'Kefa and First Steps', 900,  'solved',    'Longest non-decreasing run.'),
    ( 6, 'demo',  '455A', 'Boredom',              1500, 'attempted', 'Count values, then dp over the value axis.'),
    ( 7, 'demo',  '160A', 'Twins',                900,  'todo',      ''),
    ( 8, 'demo',  '466C', 'Number of Ways',       1700, 'todo',      ''),
    ( 9, 'demo',  '1A',   'Theatre Square',       1000, 'solved',    'ceil(n/a) * ceil(m/a), use 64-bit.'),
    (10, 'demo',  '158A', 'Next Round',           800,  'todo',      ''),
    (11, 'alice', '20C',  'Dijkstra?',            1900, 'solved',    'Classic, print the path.'),
    (12, 'bob',   '4A',   'Watermelon',           800,  'attempted', 'Forgot the n = 2 case.')
) AS v (n, username, external_id, title, rating, status, notes)
JOIN users u ON u.username = v.username
ORDER BY v.n;

INSERT INTO problem_tags (problem_id, tag_id)
SELECT p.id, t.id
FROM (VALUES
    ('demo', '4A',   'math'), ('demo', '4A', 'brute force'),
    ('demo', '71A',  'strings'),
    ('demo', '231A', 'brute force'), ('demo', '231A', 'greedy'),
    ('demo', '50A',  'greedy'), ('demo', '50A', 'math'),
    ('demo', '580A', 'dp'), ('demo', '580A', 'implementation'),
    ('demo', '455A', 'dp'),
    ('demo', '160A', 'greedy'), ('demo', '160A', 'sortings'),
    ('demo', '466C', 'binary search'), ('demo', '466C', 'data structures'),
    ('demo', '466C', 'dp'), ('demo', '466C', 'two pointers'),
    ('demo', '1A',   'math'),
    ('demo', '158A', 'implementation'),
    ('alice', '20C', 'graphs'),
    ('bob',  '4A',   'math')
) AS v (username, external_id, tag)
JOIN users u    ON u.username = v.username
JOIN problems p ON p.user_id = u.id AND p.platform = 'codeforces' AND p.external_id = v.external_id
JOIN tags t     ON t.name = v.tag;

INSERT INTO attempts (problem_id, verdict, minutes, attempted_at)
SELECT p.id, v.verdict, v.minutes, v.attempted_at
FROM (VALUES
    ('demo',  '4A',   'AC',  12, now() - interval '40 days'),
    ('demo',  '71A',  'AC',   5, now() - interval '21 days'),
    ('demo',  '231A', 'WA',  10, now() - interval '6 days'),
    ('demo',  '231A', 'AC',   7, now() - interval '6 days' + interval '20 minutes'),
    ('demo',  '50A',  'AC',   9, now() - interval '2 days'),
    ('demo',  '580A', 'WA',  25, now() - interval '1 day'),
    ('demo',  '580A', 'AC',  18, now() - interval '1 day' + interval '40 minutes'),
    ('demo',  '455A', 'WA',  45, now() - interval '3 days'),
    ('demo',  '455A', 'TLE', 60, now() - interval '1 day'),
    ('demo',  '1A',   'WA',  15, now() - interval '30 days'),
    ('demo',  '1A',   'AC',   8, now() - interval '30 days' + interval '20 minutes'),
    ('alice', '20C',  'AC',  55, now() - interval '5 days'),
    ('bob',   '4A',   'WA',   4, now() - interval '2 days')
) AS v (username, external_id, verdict, minutes, attempted_at)
JOIN users u    ON u.username = v.username
JOIN problems p ON p.user_id = u.id AND p.platform = 'codeforces' AND p.external_id = v.external_id;

-- +goose Down
DELETE FROM users
WHERE username IN ('demo', 'alice', 'bob', 'carol', 'dave', 'erin', 'frank', 'grace', 'heidi', 'ivan');
DELETE FROM tags
WHERE name IN ('math', 'brute force', 'strings', 'greedy', 'dp', 'implementation', 'sortings',
               'binary search', 'data structures', 'two pointers', 'graphs', 'number theory');
