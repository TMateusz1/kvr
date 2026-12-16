// Fixed travel vocabulary and synthetic review history for the README.
const words = [
  ['train station', 'dworzec kolejowy', 'Gdzie jest dworzec kolejowy?'],
  ['ticket', 'bilet', 'Poproszę jeden bilet do Krakowa.'],
  ['platform', 'peron', 'Z którego peronu odjeżdża pociąg?'],
  ['departure', 'odjazd', 'O której jest odjazd?'],
  ['arrival', 'przyjazd'], ['seat', 'miejsce'], ['suitcase', 'walizka'],
  ['timetable', 'rozkład jazdy'], ['delay', 'opóźnienie'], ['tram', 'tramwaj'],
  ['bus stop', 'przystanek'], ['airport', 'lotnisko'], ['journey', 'podróż'],
  ['city centre', 'centrum miasta'], ['old town', 'stare miasto'], ['market square', 'rynek'],
  ['street', 'ulica'], ['bridge', 'most'], ['museum', 'muzeum'], ['river', 'rzeka'],
  ['map', 'mapa'], ['bookshop', 'księgarnia'], ['bakery', 'piekarnia'],
  ['breakfast', 'śniadanie'], ['coffee', 'kawa'], ['tea', 'herbata'],
  ['water', 'woda'], ['bill', 'rachunek'], ['reservation', 'rezerwacja'],
  ['hotel room', 'pokój hotelowy'], ['key', 'klucz'], ['lift', 'winda'],
  ['entrance', 'wejście'], ['exit', 'wyjście'], ['reception', 'recepcja'],
  ['directions', 'wskazówki dojazdu'],
];

module.exports = function seed(db, today) {
  const day = 86400;
  const start = today.getTime() / 1000;
  db.exec(`DELETE FROM cards;
    UPDATE decks SET title='Everyday Polish', description='Getting around by train and exploring the city.',
      key_lang='en-US', value_lang='pl-PL' WHERE id=1;`);
  const insert = db.prepare(`INSERT INTO cards
    (id,deck_id,term,translation,notes,due,rev_due,interval,rev_interval,ease,rev_ease,reviews,rev_reviews)
    VALUES (?,1,?,?,?,?,?,?,?,2.5,2.5,0,0)`);
  words.forEach(([key, value, note = ''], i) => {
    const interval = i >= 32 ? 0 : [4, 12, 24, 8, 2, 35, 18, 30][i % 8];
    const due = start + (i < 6 ? i * 3600 : i >= 32 ? 36000 : (1 + (i * 7) % interval) * day);
    insert.run(i + 1, key, value, note, due, start + ((i * 11) % (interval || 1)) * day, interval, interval);
  });
  const review = db.prepare('INSERT INTO review_events (deck_id,card_id,at,rating,reverse) VALUES (1,?,?,?,?)');
  let state = 42;
  const pick = n => Math.floor(((state = (state * 16807) % 2147483647) / 2147483647) * n);
  for (let ago = 364; ago >= 0; ago--) {
    if (ago >= 14 && (ago === 14 || pick(4) === 0)) continue;
    const count = ago ? 2 + pick(15) : 12;
    const offset = pick(32);
    for (let i = 0; i < count; i++) {
      review.run(1 + (offset + i) % 32, start - ago * day + 28800 + i * 60,
        [1, 2, 3, 3, 3, 3, 3, 4, 4, 4][pick(10)], pick(2));
    }
  }
  db.exec(`UPDATE cards SET
    reviews=(SELECT COUNT(*) FROM review_events WHERE card_id=cards.id AND reverse=0),
    rev_reviews=(SELECT COUNT(*) FROM review_events WHERE card_id=cards.id AND reverse=1)`);
};
