# Photo credits — RenewOn.app

Every photo here is free for commercial use with **no attribution required**
(Unsplash License or Pexels License). Credited anyway, because it costs nothing
and the photographers earned it.

Sourced with the same process as sneat.app (`sneat-apps/landings/PHOTO_CREDITS.md`),
by parallel sourcing agents. Sources are recorded so a future edit can tell what
a photo *is* before deciding whether it still fits — and so nobody has to
re-litigate its licence.

## Rules for adding a photo

Same as sneat.app — repeated here so this file stands alone:

1. **Unsplash free tier or Pexels only.** Reject anything marked **Unsplash+** —
   it looks free in search results and is not.
2. **Reject AI-generated images.** One hero candidate was caught and rejected
   here for being credited to "AI25.Studio". This site's whole argument is that
   we don't fake things.
3. **Obey the trust gradient** (backstage `marketing/brand-strategy/trust-gradient.md`):
   the **homepage hero** must look like *ordinary life — a real Tuesday, not a
   campaign*. Interior/lower-fold images may be a touch warmer.
4. **No glossy clichés.** No staged reaction faces, no showroom kitchens, no
   cold blue/grey fintech shots.
5. **Landscape**, ≥1600px wide (hero ≥2400px). Verify *after* downloading — the
   `scene-car` candidate first arrived portrait and had to be re-sourced.
6. **Warm palette** to sit under RenewOn's dark-teal scrim: amber, honey, oat,
   wood, warm daylight. The UI accent is teal, but cold blue/grey *photos* fight
   the design.
7. **Write alt text from the actual image** (in `src/i18n/copy/{en,ru}.ts`),
   never from the search description.

## Homepage

| File | Slot | Source | Photo page | Photographer |
| --- | --- | --- | --- | --- |
| `home-hero.jpg` | Hero | Pexels | [20092326](https://www.pexels.com/photo/woman-sitting-at-dinning-table-with-laptop-20092326/) | Lucie Liz |
| `home-chaos.jpg` | The pile | Unsplash | [FnbB4Oj95ek](https://unsplash.com/photos/a-pile-of-mail-sitting-on-top-of-a-table-FnbB4Oj95ek) | Tolga Deniz Aran |
| `scene-car.jpg` | Scene · insurance | Pexels | [4173099](https://www.pexels.com/photo/happy-woman-with-car-key-in-modern-automobile-during-car-trip-4173099/) | Gustavo Fring |
| `scene-passport.jpg` | Scene · passport | Pexels | [7310015](https://www.pexels.com/photo/close-up-shot-of-a-passport-and-tickets-on-top-of-a-laptop-7310015/) | RDNE Stock project |
| `scene-subscription.jpg` | Scene · subscription | Pexels | [6964363](https://www.pexels.com/photo/couple-people-coffee-laptop-6964363/) | Mikhail Nilov |
| `home-cta.jpg` | Closing CTA band | Pexels | [1471991](https://www.pexels.com/photo/person-laying-on-sofa-while-reading-book-1471991/) | Lisa (fotios-photos) |

All six are landscape, ≥1600px wide (hero 2400×1600), warm-toned, free-licensed,
human-photographed. Astro optimises them to responsive WebP at build.

## Known weak spots

Recorded honestly rather than quietly tolerated:

- **`scene-subscription.jpg`** — the foreground (oak table, warm skin tones,
  amber mug, a couple reviewing bills) is exactly the subject and warm, but there
  is a **blue marbled backsplash** in the background. Minor and out of focus, so
  kept; if a zero-blue version is wanted, Pexels
  [8788646](https://www.pexels.com/photo/woman-holding-a-bank-card-and-using-laptop-8788646/)
  (Darina Belonogova) is a warmer alternative.
- **`scene-car.jpg`** — a woman leaning out of an ordinary car window holding the
  key: warm and un-showroom, but reads a little "road trip" rather than
  "insurance admin". The more literal subject (a car-insurance form filled in
  inside a car, Pexels
  [8943323](https://www.pexels.com/photo/person-writing-on-a-clipboard-inside-the-vehicle-8943323/))
  was darker/cooler; swap if a warmer form-filling shot turns up.
- **`home-chaos.jpg`** — genuine everyday post piling on a table. Deliberately
  chosen over the vintage wax-seal/twine "love letters" shots that dominate this
  search (they read nostalgic, not "unopened bills this week").

## Rejections worth remembering

- Hero candidate `woman-sitting-at-a-table-writing-on-a-notebook-4442103` —
  credited to **AI25.Studio** (AI-generated). Rejected per rule 2.
- Several warm coffee/laptop and tea/reading candidates download **portrait**
  despite landscape-looking previews — rejected per rule 5.
- No Unsplash+ images were used; every final is Pexels/Unsplash free-tier with a
  named human photographer.
