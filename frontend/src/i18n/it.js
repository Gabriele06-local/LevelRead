export default {
  app: { tagline: 'Letture in Inglese', footer: 'Nessun account · Nessun dato salvato · Senza stato' },
  step: { level: 'Qual è il tuo livello?', topic: 'Cosa vuoi leggere?' },
  sub: { level: 'Scegli il tuo livello CEFR così adatto il testo alle tue capacità.', topic: 'Scegli un argomento o scrivi qualcosa che ti interessa.' },
  level: {
    'A1-A2': 'Principiante', B1: 'Intermedio', 'B1-B2': 'Intermedio Alto',
    C1: 'Avanzato', 'C1-C2': 'Competente', C2: 'Padronanza',
  },
  topic: {
    placeholder: 'O scrivi un argomento...',
    chips: ['Tecnologia', 'Scienza', 'Natura', 'Sport', 'Viaggi', 'Salute', 'Affari', 'Cultura'],
    news: 'Usa notizie attuali',
    length: 'Lunghezza', short: 'Breve', long: 'Lunga',
    generate: 'Genera', back: 'Indietro',
  },
  reading: {
    loading: 'Generazione del testo...',
    tryAgain: 'Riprova', change: 'Cambia opzioni', newText: 'Nuovo testo',
    verified: 'Verificato', unverified: 'Non verificato',
    source: 'Fonte:', newsOffline: 'Notizie non disponibili — testo generico',
    translate: 'Traduci', explanation: 'Spiegazione', translation: 'Traduzione',
    error: {
      rate_limited: 'Troppe richieste. Aspetta un momento e riprova.',
      generation_failed: 'Il servizio non è disponibile. Riprova più tardi.',
      default: 'Qualcosa è andato storto. Riprova.',
    },
  },
}
