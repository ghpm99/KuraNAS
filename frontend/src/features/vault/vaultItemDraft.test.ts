import { buildDraftFromItem, buildItemInputFromDraft, emptyVaultItemDraft } from './vaultItemDraft';
import { buildVaultItem } from './vaultTestFixtures';

describe('vaultItemDraft', () => {
    it('prefills an edit draft without the password', () => {
        const draft = buildDraftFromItem(buildVaultItem(3));

        expect(draft).toEqual({
            title: 'Item 3',
            username: 'usuario3',
            password: '',
            url: 'https://site3.example.com/login',
            notes: 'Notas 3',
        });
    });

    it('survives an item with missing fields', () => {
        const partialItem = { id: 1 } as unknown as Parameters<typeof buildDraftFromItem>[0];

        expect(buildDraftFromItem(partialItem)).toEqual({ ...emptyVaultItemDraft });
    });

    it('omits a blank password so the server keeps the current one', () => {
        expect(buildItemInputFromDraft({ ...emptyVaultItemDraft, title: 'x' })).not.toHaveProperty(
            'password'
        );
    });

    it('sends a typed password', () => {
        expect(
            buildItemInputFromDraft({ ...emptyVaultItemDraft, title: 'x', password: 'abc' })
        ).toHaveProperty('password', 'abc');
    });
});
