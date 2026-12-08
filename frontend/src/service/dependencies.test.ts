jest.mock('./index', () => ({
    apiBase: {
        get: jest.fn(),
    },
}));

import { apiBase } from './index';
import { getExternalDependencies } from './dependencies';

const mockedApi = apiBase as unknown as { get: jest.Mock };

describe('service/dependencies', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('gets the external dependencies from the configuration route', async () => {
        const dependencies = [
            {
                name: 'ffmpeg',
                installed: true,
                version: '8.0.1',
                enables: 'enables',
                unavailable_without: 'unavailable',
            },
        ];
        mockedApi.get.mockResolvedValue({ data: dependencies });

        await expect(getExternalDependencies()).resolves.toEqual(dependencies);
        expect(mockedApi.get).toHaveBeenCalledWith('/configuration/dependencies');
    });
});
