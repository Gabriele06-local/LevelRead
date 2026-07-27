export default {
  app: { tagline: 'Lecture en Anglais', footer: 'Pas de compte · Aucune donnée sauvegardée · Sans état' },
  step: { level: 'Quel est votre niveau ?', topic: 'Que voulez-vous lire ?' },
  sub: { level: 'Choisissez votre niveau CEFR pour adapter le texte à vos compétences.', topic: 'Choisissez un sujet ou écrivez quelque chose qui vous intéresse.' },
  level: {
    'A1-A2': 'Débutant', B1: 'Intermédiaire', 'B1-B2': 'Intermédiaire Supérieur',
    C1: 'Avancé', 'C1-C2': 'Compétent', C2: 'Maîtrise',
  },
  topic: {
    placeholder: 'Ou écrivez votre propre sujet...',
    chips: ['Technologie', 'Science', 'Nature', 'Sports', 'Voyages', 'Santé', 'Affaires', 'Culture'],
    news: 'Utiliser les actualités',
    length: 'Longueur', short: 'Court', long: 'Long',
    generate: 'Générer', back: 'Retour',
  },
  reading: {
    loading: 'Génération du texte...',
    tryAgain: 'Réessayer', change: 'Modifier les options', newText: 'Nouveau texte',
    verified: 'Vérifié', unverified: 'Non vérifié',
    source: 'Source :', newsOffline: 'Actualités indisponibles — texte générique',
    translate: 'Traduire', explanation: 'Explication', translation: 'Traduction',
    error: {
      rate_limited: 'Trop de demandes. Veuillez patienter et réessayer.',
      generation_failed: 'Le service est temporairement indisponible. Veuillez réessayer.',
      default: 'Une erreur est survenue. Veuillez réessayer.',
    },
  },
}
