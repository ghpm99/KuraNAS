import { ExternalDependency } from '@/types/dependencies';
import { apiBase } from '.';

export const getExternalDependencies = async () => {
    const response = await apiBase.get<ExternalDependency[]>('/configuration/dependencies');
    return response.data;
};
