import { Link } from 'react-router-dom';
import styles from './DocumentName.module.css';

type DocumentNameProps = {
    name: string;
    className?: string;
    href?: string;
};

const DocumentName = ({ name, className, href }: DocumentNameProps) => {
    if (!href) {
        return (
            <span className={className} title={name}>
                {name}
            </span>
        );
    }

    return (
        <Link to={href} className={`${className ?? ''} ${styles.openLink}`} title={name}>
            {name}
        </Link>
    );
};

export default DocumentName;
