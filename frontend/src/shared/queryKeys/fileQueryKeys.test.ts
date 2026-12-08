import { allFileQueryKeys, documentsQueryKey, fileQueryKeys, homeQueryKey } from './fileQueryKeys';

describe('fileQueryKeys', () => {
    it('includes the documents cache in the listing and full invalidation lists', () => {
        expect(fileQueryKeys).toContain(documentsQueryKey);
        expect(allFileQueryKeys).toContain(documentsQueryKey);
    });

    it('includes the Home cache so file mutations refresh it', () => {
        expect(fileQueryKeys).toContain(homeQueryKey);
        expect(allFileQueryKeys).toContain(homeQueryKey);
    });
});
