export default {
  app: { tagline: 'English Reader AI', footer: 'No account · No data saved · Stateless by design' },
  step: { level: "What's your level?", topic: "What do you want to read about?" },
  sub: { level: 'Pick your CEFR level so I can match the text to your skills.', topic: 'Choose a topic or type anything you are curious about.' },
  level: {
    'A1-A2': 'Beginner', B1: 'Intermediate', 'B1-B2': 'Upper Intermediate',
    C1: 'Advanced', 'C1-C2': 'Proficient', C2: 'Mastery',
  },
  topic: {
    placeholder: 'Or write your own topic...',
    chips: ['Technology', 'Science', 'Nature', 'Sports', 'Travel', 'Health', 'Business', 'Culture'],
    news: 'Use latest news',
    length: 'Length', short: 'Short', long: 'Long',
    generate: 'Generate', back: 'Back',
  },
  reading: {
    loading: 'Generating your reading text...',
    tryAgain: 'Try again', change: 'Change options', newText: 'New text',
    verified: 'Verified', unverified: 'Unverified',
    source: 'Source:', newsOffline: 'News unavailable — showing generic text',
    translate: 'Translate', explanation: 'Explanation', translation: 'Translation',
    error: {
      rate_limited: 'Too many requests. Please wait a moment and try again.',
      generation_failed: 'The service is temporarily unavailable. Please try again.',
      default: 'Something went wrong. Please try again.',
    },
  },
}
