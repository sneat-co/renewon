/**
 * English copy — the source locale. Derives its hero/CTA furniture from
 * config.ts so it can't drift from the constants the rest of the site reads.
 *
 * Every word a reader sees on the English site is here or in config.ts.
 * Translations (./ru.ts) satisfy the same Copy contract; the type-checker names
 * anything a locale still owes.
 */
import type { Copy } from './types';
import { SITE } from '../../config';

export const en: Copy = {
  site: {
    headline: SITE.headline,
    tagline: SITE.tagline,
    description: SITE.description,
    navCta: SITE.navCta,
    navCtaShort: 'Open',
    cta: SITE.cta,
    ctaSecondary: SITE.ctaSecondary,
    ctaNote: SITE.ctaNote,
    heroMicro: '🗓️ All your renewals in one place · 🔒 Your data stays yours · 🆓 Free to start',
  },

  nav: [
    { label: 'Everyday', href: '/#scenes' },
    { label: 'What’s real', href: '/#status' },
    { label: 'Privacy', href: '/en/privacy/' },
  ],

  statusLabel: {
    live: 'Live now',
    building: 'Building',
    planned: 'Planned',
  },

  features: {
    dashboard: {
      name: 'Your renewal timeline',
      lead: 'Every renewal, expiry and quiet auto-charge in one place you actually check.',
    },
    discovery: {
      name: 'Discover from your inbox',
      lead: 'Point RenewOn at Gmail or Outlook; it surfaces the renewals hiding in old receipts — you approve what’s real.',
    },
    monitoring: {
      name: 'Watch for what’s due',
      lead: 'Price rises, expiring cards, failed payments, deadlines that creep up — flagged before they bite.',
    },
    routing: {
      name: 'Save into your Sneat space',
      lead: 'Send a renewal’s provider, date, document and asset where they belong — one tap, always reversible.',
    },
  },

  chaos: {
    eyebrow: 'The quiet pile',
    title: 'It’s not one big thing. It’s forty small ones.',
    paras: [
      'A policy here, a passport there. A domain, a warranty, a car tax, a fixed-rate mortgage ending, three subscriptions you’d forgotten and one you meant to cancel.',
      'None of them is hard. They just never fall on the same day, or land in the same place — so the only thing holding them together is you, remembering. Until the one you forget costs money, a trip, or an afternoon on hold.',
    ],
  },

  day: {
    eyebrow: 'An ordinary week',
    title: 'One week you didn’t have to hold in your head',
    lead: 'Nothing dramatic. Just a few things that didn’t need you to remember them.',
    beats: {
      discovery: {
        what: 'The car-insurance renewal landed in your inbox — quietly £140 up on last year.',
      },
      monitoring: {
        what: 'A free trial you’d forgotten was two days from its first charge — while cancelling was still one tap.',
      },
      routing: {
        what: 'The new provider, its renewal date and the policy PDF slotted into your space without you retyping a thing.',
      },
      dashboard: {
        what: 'The boiler service, the domain and the gym all fell due the same week — and not one of them surprised you.',
      },
    },
    creditPrefix: 'that was',
    closing: 'The small stuff, handled — so you could get on with the rest.',
    honest:
      'That’s how RenewOn is meant to feel. Today it tracks what you add; the inbox-scanning and price-watching are being built —',
    honestLink: 'here’s what’s real',
  },

  scenes: {
    eyebrow: 'What it actually saves you from',
    title: 'You’ve had at least one of these',
    lead: 'Not features. The specific, annoying moments RenewOn is built to stop.',
    todayLabel: 'Today',
    withLabel: 'With RenewOn',
    items: [
      {
        emoji: '🚗',
        title: 'The insurance that renewed itself',
        scene:
          'Your car insurance rolled over at renewal — £180 dearer than the same company quotes a new customer.',
        without:
          'You notice when the payment leaves the account. Too late to switch, too annoyed to shop around, so you pay it.',
        with: 'You saw the renewal price three weeks out, next to last year’s, with time for one phone call.',
        alt: 'A woman leaning out of an ordinary car window on a sunny day, holding the car key.',
      },
      {
        emoji: '🛂',
        title: 'The passport with a hidden deadline',
        scene:
          'Your passport had eight months left. Plenty — except the country you booked wants six, counting from the day you land.',
        without: 'You learn the rule at the airline desk, holding a boarding pass you can’t use.',
        with: 'RenewOn counted from the trip, not the expiry date, and told you in February.',
        alt: 'A passport and boarding-pass tickets resting on a laptop keyboard.',
      },
      {
        emoji: '💸',
        title: 'The trial that quietly became a subscription',
        scene:
          'A 30-day trial you signed up for in a hurry. Day 31, £11.99. Every month since, unnoticed.',
        without: 'You find it on a statement months later and can’t even remember what it was for.',
        with: 'You got a nudge two days before the first charge, while cancelling was still one tap.',
        alt: 'A couple at a kitchen table going through bills and paperwork with a laptop, calculator and coffee.',
      },
    ],
  },

  connections: {
    eyebrow: 'Not a walled garden',
    title: 'It fits the rest of your Sneat space',
    lead: 'A renewal is never just a date. It has a provider, a document, a thing it covers — and those belong with the rest of your life, not locked in another app.',
    because: {
      contacts:
        'so a reminder arrives with the phone number you’ll actually need to call — not just a name.',
      calendar:
        'so the renewal sits beside birthdays and the dentist, in the calendar you already look at.',
      assets: 'so when the warranty’s up, it already knows which washing machine.',
      documents: 'so the policy PDF is one tap away while you’re on hold to them.',
      requoter:
        'so when it’s worth switching, the new quote starts with everything already filled in.',
    },
    note: 'The modules RenewOn saves into are live across the Sneat platform. The automatic hand-off from RenewOn is part of what’s being built.',
  },

  status: {
    eyebrow: 'Honestly, where we are',
    title: 'What’s real today',
    leadHtml:
      'RenewOn shows you the whole picture and tells you plainly which parts you can use now. <strong>You can track renewals today; the rest is being built.</strong>',
    liveHeading: 'You can use today',
    comingHeading: 'Being built',
    foot: 'A site that volunteers what it hasn’t finished is doing something almost nobody does. That’s deliberate — it’s the part that makes the rest worth believing.',
  },

  privacy: {
    eyebrow: 'Why you can trust us with this',
    title: 'You’re the customer, not the product',
    leadHtml:
      'An app that holds the admin of your whole life has to answer one question first: <strong>can I trust you with it?</strong> Here’s the honest version — and it isn’t a promise, it’s how we make money.',
    usual: {
      heading: 'The usual free app',
      line: 'You’re the product.',
      body: 'Most free apps that hold your life earn from knowing it — and the more they know, the more there is to sell.',
    },
    ours: {
      heading: 'RenewOn',
      line: 'You’re the customer.',
      body: 'Free to start. Want more, you pay us — like a shop. We sell the tool, not the person holding it.',
    },
    incentiveHtml:
      'And that’s the reassuring part: <strong>it isn’t that we’re nice.</strong> We’re building something you’d trust with the boring, sensitive admin of a whole life — and selling that data would wreck the only thing we have to sell. Your interests and ours point the same way, which outlasts any promise.',
    tiles: [
      {
        heading: 'Yours to take',
        body: 'Export or delete everything, whenever. Leaving is a button, not a support ticket.',
      },
      {
        heading: 'You approve every save',
        body: 'Nothing lands in your Sneat space until you say so. Discovery proposes; you decide.',
      },
      {
        heading: 'Never sold',
        body: 'We earn from useful software and automation — never from selling what you keep here.',
      },
    ],
    cta: 'Read the whole deal',
  },

  payoff: {
    eyebrow: 'The point',
    title: 'What quietly stops happening',
    lead: 'No promised hours saved, no invented number. Just the things that stop going wrong.',
    items: [
      { emoji: '💸', strike: 'You stop paying', rest: 'for the thing you forgot to cancel.' },
      { emoji: '😰', strike: 'You stop finding out', rest: 'at the airline desk.' },
      {
        emoji: '📈',
        strike: 'You stop quietly paying',
        rest: 'the loyalty penalty every renewal.',
      },
      {
        emoji: '🧾',
        strike: 'You stop hunting the inbox',
        rest: 'for the policy number while they’re on hold.',
      },
      { emoji: '🔁', strike: 'You stop rebuying', rest: 'the warranty you already had.' },
      {
        emoji: '🧠',
        strike: 'You stop keeping',
        rest: 'fifteen expiry dates in your head.',
      },
    ],
  },

  ctaBand: {
    heading: 'Never let anything important expire again',
    text: 'Start with the renewals you already know about. It gets better the more of your life it quietly keeps an eye on.',
  },

  footer: {
    main: {
      title: 'RenewOn',
      links: [
        { label: 'How it fits', href: '/#connections' },
        { label: 'What’s real', href: '/#status' },
        { label: 'Privacy', href: '/en/privacy/' },
        { label: 'Tech stack', href: '/en/about/tech-stack/' },
        { label: 'Open the app', href: '/login' },
      ],
    },
    piecesTitle: 'What it does',
    about: {
      title: 'Sneat',
      links: [
        { label: 'The Sneat ecosystem', href: 'https://sneat.co/products/' },
        { label: 'About Sneat', href: 'https://sneat.co/' },
      ],
    },
    copyright: 'Sneat',
    ecosystem: {
      before: 'Part of the ',
      link: 'Sneat ecosystem',
      after: '.',
    },
  },

  breadcrumbHome: 'RenewOn',

  privacyPage: {
    seoTitle: 'Privacy — the deal, in plain words',
    seoDescription:
      'What RenewOn keeps, what it never does, and why selling your data would be against our own interest. No legal wall — just the deal.',
    breadcrumb: 'Privacy',
    title: 'The deal, in plain words',
    lede: 'You’re about to hand an app the quiet admin of your whole life. You deserve to know exactly what you’re committing to — not ten pages of legal text, but the deal.',
    short: {
      eyebrow: 'The short version',
      title: 'You pay with money, or not at all — never with your data',
      lead: 'RenewOn is free to start, and paid features are paid for with money. Your renewals are yours: export or delete them whenever, and we never sell them.',
    },
    promises: [
      {
        emoji: '🙋',
        title: 'You’re the customer',
        text: 'We make money from software people choose to pay for — not from knowing you. Selling your data would destroy the only thing we sell.',
      },
      {
        emoji: '✅',
        title: 'You approve every save',
        text: 'Anything RenewOn discovers is a proposal until you accept it. Nothing is written into your Sneat space behind your back.',
      },
      {
        emoji: '📤',
        title: 'You can leave with everything',
        text: 'Export it all, or delete it all, whenever you like. No retention trick, no "contact support to close".',
      },
    ],
    exchange: {
      eyebrow: 'What you give, what you get',
      title: 'A fair swap, spelled out',
      lead: 'So there’s no small print, here’s both sides of it.',
      giveHeading: 'What you give',
      give: [
        'The renewals, dates and documents you choose to add.',
        'If you connect an inbox (once that’s built), read-access to find renewal emails — and only those.',
        'Basic, ad-free usage analytics so we can see what to fix. Off until you accept, in the EU/UK.',
      ],
      getHeading: 'What you get',
      get: [
        'One place that remembers your renewals so you don’t have to.',
        'Warnings before things lapse, rise in price, or quietly recharge.',
        'Your renewal facts routed into the rest of your Sneat space, under your control.',
      ],
      neverLabel: 'What we never do',
      never: 'We never sell, rent or trade your data, and we never use it to target ads. Not as a favour — because it’s against our own interest.',
    },
    answers: {
      eyebrow: 'The awkward questions',
      title: 'The things you’d actually want to ask',
      lead: 'Including the ones most privacy pages hope you won’t.',
    },
    questions: [
      {
        q: 'If it’s free, how do you make money?',
        a: 'The standard version is free. Some advanced features are paid, like a shop — you pay with money, not by being the product. That’s the whole model.',
      },
      {
        q: 'Do you read my email?',
        a: 'Inbox discovery isn’t built yet. When it is, you’ll connect Gmail or Outlook yourself, it will look only for renewal-related messages, and it will propose what it finds for you to approve — nothing is saved without you.',
      },
      {
        q: 'What if RenewOn shuts down?',
        a: 'Your data is exportable at any time, so you’re never locked in. We’re not going to claim it’s mathematically impossible for us to fail — that would be a nicer sentence than a true one. Being able to walk out with everything is the real protection.',
      },
      {
        q: 'Is my data encrypted?',
        a: 'We’re not going to make an encryption claim we can’t stand behind end to end. What we will say plainly: your renewals are private to you, we don’t sell them, and you can delete them at any time.',
      },
    ],
    fineprint:
      'This page is the plain-language version and reflects how RenewOn actually works today. It isn’t a contract, and it’ll grow as features ship.',
  },

  notFound: {
    seoTitle: 'Page not found',
    seoDescription: 'That page has expired — one thing RenewOn can’t renew.',
    eyebrow: '404',
    title: 'That page has expired',
    body: 'Which is ironic, we know. It’s the one thing RenewOn can’t renew. Let’s get you back to something that’s still valid.',
    backHome: 'Back to the start',
  },

  photos: {
    hero: 'A woman at a warm wooden table typing on a laptop and writing in a notebook, a glass of water and a bowl of fruit beside her in natural daylight.',
    chaos: 'A loose pile of unopened envelopes and post stacked on a table.',
  },

  langLabel: 'Language',

  a11y: {
    skipToContent: 'Skip to content',
    primaryNav: 'Primary',
    brandHome: 'RenewOn — home',
  },
};
