# Using KVR

## Accounts

On the first launch with each database, KVR creates **admin** and assigns it all existing decks, cards and review history. Set `KVR_ADMIN_PASSWORD` before starting or save the random password printed once in the startup log (`docker compose logs kvr` for Compose). Protect those logs. Changing the variable later has no effect on initialized accounts. Only admin can open Settings, select the database for the next launch or configure AI.

Choose **Create account** for a separate account with an empty **My cards** deck. Usernames are unique ignoring case and use 3–32 ASCII letters, digits, underscores or hyphens. Use a strong password of 15–128 characters, such as a passphrase of several unrelated words. There is no email verification or password reset. Sessions last seven days or until sign-out.

To change your password, select your username in the top bar. Enter your current password and a new one that meets the same requirements. Other sessions are signed out. This also works for admin.

Registration is open by default. To limit signups, open **Settings** as admin, enable the **APP_TOKEN** requirement, enter a random token and save. Anyone with the token can create an account. Share it privately and replace it to stop accepting the old token. Existing users sign in as usual.

KVR stores the token in plain text in `config.toml`. Settings shows whether a token is saved. Leave the field blank to keep it, including when switching the requirement off. Protect the file and its backups.

Every account can use the same provider key when AI is enabled, which may incur charges. Keep access limited to trusted users.

## Decks

Choose **New deck** to start a collection. Give it a title and describe the relationship between the two sides. For example, a **Chemistry** deck might use “Element name in English → chemical symbol”. In **Cards**, use the pencil beside the title to edit the deck.

Keep each card to one key and one short value, such as **Iron → Fe**. Put longer definitions and explanations in Notes. To move a card, edit it and choose a different deck. Its schedule follows it. Past ratings stay in the deck where you earned them.

The deck selector controls Cards, Study, bonus practice and Stats. New databases start with **World capitals**. Collections from before deck support appear under **My cards**.

## Study

Choose **Key → Value** or **Value → Key** and a mode.

- **Reveal** flips the card on a click or Space.
- **Write** lets you type your answer and press Enter to check it. Choose **Show answer** to skip. Case and extra whitespace are ignored. Under **Options**, choose whether to accept alternative answers separated by a slash or semicolon, ignore hints in parentheses and flag minor typos or accent differences as almost correct.

Rate with **1** Again, **2** Hard, **3** Good or **4** Easy. A scheduled rating updates the review schedule. Each direction has its own schedule. Admins can choose SM-2 or FSRS in **Settings**. This browser remembers your choices.

Set the key and value languages in **Cards → Edit deck**. Open **Study → Options** to choose a voice for each language and turn on **Auto-speak answers**. Use the speaker button to hear the visible side.

Choose **Bury** to hide a card until tomorrow or **Suspend** to hide it until you resume it in **Cards**.

### Bonus practice

After a session summary or once you catch up on every due card, KVR offers bonus practice. Keep drilling without touching the schedule. No bonus rating moves a due date, even in **All** mode.

- **Weak cards** drills the 15 cards with the highest share of Again and Hard ratings.
- **Mistakes** replays cards you rated Again or Hard in the last 7 days, newest mistake first.
- **Ahead** previews cards due in the next 7 days.
- **Random** shuffles 20 cards. **Reverse** does the same in the opposite direction.
- **All** runs every card in due order.
- **Endless** keeps drawing one card at a time from the weak, mistakes, ahead and random pools with weights 40/25/20/15. It avoids immediate repeats and prioritizes newly due cards.

Bonus ratings still count in your stats and feed the weak and mistakes pools.

## Stats

Stats shows your review history grouped by the browser's local day. Pick a period of 7, 30 or 90 days or all time. The dashboard separates scheduled reviews from bonus practice, so extra drilling is easy to tell apart from your spaced repetition. Recall is the percentage of ratings other than Again. In Cards, hover or focus a key to see its counts in this deck split into scheduled reviews and bonus practice.

Every rating records an event with the deck ID, card ID, time and rating. Bonus events also carry their practice mode. Events stay after you delete a card and never include its text. Only reviews made after the upgrade to schema version 2 appear. KVR does not invent history for earlier reviews.

## Optional AI tools

AI is off by default. As admin, open **Settings**, check **Enable AI**, enter your provider's API key and model ID, and save. Use the default OpenAI base URL `https://api.openai.com/v1` or enter an OpenAI-compatible base URL such as `https://openrouter.ai/api/v1`. KVR appends `/chat/completions`. Changing providers clears any draft key and requires entering a key again. If the saved AI fields fail validation at startup, KVR keeps study available and shows a warning in Settings.

Only clicking a button marked **AI** sends a request. Saving settings checks the fields locally. Provider charges may apply.

Every AI request includes the deck title and description. Leave private information out of those fields.

- **Study → Explain my answer** sends your typed answer and the card to the provider when you request feedback on an incorrect or almost correct answer.
- **Study → Hint** sends the visible side and the expected answer. KVR asks for a short clue and checks for the answer in the response. Switching modes, directions, cards or decks dismisses the hint and cancels pending requests. Your provider may still charge for a request it received.
- **Stats → Summarize mistakes** sends up to 100 current pairs with the most Again and Hard ratings in this deck, plus their counts. It includes practice and all time periods. The model suggests what to revisit and a memory exercise.
- **Cards → Generate cards** sends a count of 1–30 and an optional focus such as “transition metals”. The deck description tells the model which side is which and what language to use. KVR checks the batch before saving it, including an 80-character limit per side. Review new cards for accuracy and overlap with existing cards.

KVR stores the key in plain text under `[ai]` in the local `config.toml`. Settings shows the file path. Turning AI off hides the tools and retains the key. To erase it, stop KVR and clear `api_key` with `enabled = false`. Protect config backups and keep KVR on a trusted device.
