import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import useDebouncedValue from '@/components/hooks/useDebouncedValue/useDebouncedValue';

const searchQueryParam = 'q';
const searchDebounceMs = 300;

/**
 * Texto de busca do cofre: o campo responde na hora, o texto enviado ao servidor espera 300 ms
 * e fica na URL (`?q=`), de modo que F5 reproduz a mesma lista.
 */
const useVaultSearch = () => {
    const [searchParams, setSearchParams] = useSearchParams();
    const [typedText, setTypedText] = useState(searchParams.get(searchQueryParam) ?? '');
    const searchText = useDebouncedValue(typedText.trim(), searchDebounceMs);

    useEffect(() => {
        setSearchParams(
            (currentParams) => {
                const nextParams = new URLSearchParams(currentParams);
                if (searchText) nextParams.set(searchQueryParam, searchText);
                else nextParams.delete(searchQueryParam);
                return nextParams;
            },
            { replace: true }
        );
    }, [searchText, setSearchParams]);

    return {
        typedText,
        searchText,
        hasSearch: searchText !== '',
        changeSearch: setTypedText,
        clearSearch: () => setTypedText(''),
    };
};

export default useVaultSearch;
