package generator

// CSSStyles contains the styles for the store
const CSSStyles = `
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
            background-color: white;
            min-height: 100vh;
        }

        .header {
            border-bottom: 1px solid #f3f4f6;
            padding: 1.5rem 1.5rem;
            display: flex;
            justify-content: space-between;
            align-items: center;
            position: relative;
        }

        .header h1 {
            font-size: 1.5rem;
            font-weight: 300;
            letter-spacing: 0.05em;
        }

        .header-right {
            display: flex;
            align-items: center;
            gap: 0.5rem;
            position: relative;
        }

        .cart-icon {
            position: relative;
            padding: 0.5rem;
            cursor: pointer;
        }

        .cart-count {
            position: absolute;
            top: -5px;
            right: -5px;
            background-color: #1f2937;
            color: white;
            border-radius: 50%;
            width: 1.25rem;
            height: 1.25rem;
            display: flex;
            justify-content: center;
            align-items: center;
            font-size: 0.75rem;
        }

        .auth-container {
            position: relative;
        }

        .auth-btn {
            padding: 0.5rem 1rem;
            border: 1px solid #d1d5db;
            border-radius: 0.375rem;
            background-color: white;
            cursor: pointer;
            font-size: 0.875rem;
            color: #374151;
            transition: background-color 0.15s;
        }

        .auth-btn:hover {
            background-color: #f3f4f6;
        }

        .dropdown-menu {
            position: absolute;
            top: 100%;
            right: 0;
            background-color: white;
            border: 1px solid #e5e7eb;
            border-radius: 0.375rem;
            box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
            min-width: 160px;
            z-index: 1000;
            display: none;
        }

        .dropdown-menu.show {
            display: block;
        }

        .dropdown-item {
            display: block;
            padding: 0.5rem 1rem;
            color: #1f2937;
            text-decoration: none;
            transition: background-color 0.15s;
        }

        .dropdown-item:hover {
            background-color: #f3f4f6;
        }

        .modal {
            display: none;
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background-color: rgba(0, 0, 0, 0.5);
            z-index: 100;
            align-items: center;
            justify-content: center;
        }

        .modal.show {
            display: flex;
        }

        .modal-content {
            background-color: white;
            padding: 2rem;
            border-radius: 0.5rem;
            max-width: 400px;
            width: 90%;
            box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
            position: relative;
        }

        .close-btn {
            position: absolute;
            top: 1rem;
            right: 1rem;
            font-size: 1.5rem;
            cursor: pointer;
            background: none;
            border: none;
            color: #9ca3af;
        }

        .form-group {
            margin-bottom: 1rem;
        }

        .form-group label {
            display: block;
            margin-bottom: 0.5rem;
            font-weight: 500;
            color: #1f2937;
        }

        .form-group input {
            width: 100%;
            padding: 0.5rem;
            border: 1px solid #d1d5db;
            border-radius: 0.375rem;
            font-size: 1rem;
        }

        .form-actions {
            margin-top: 1.5rem;
            display: flex;
            gap: 0.5rem;
        }

        .btn-primary, .btn-secondary {
            padding: 0.5rem 1rem;
            border: none;
            border-radius: 0.375rem;
            cursor: pointer;
            font-size: 1rem;
            transition: background-color 0.15s;
        }

        .btn-primary {
            background-color: #1f2937;
            color: white;
        }

        .btn-primary:hover {
            background-color: #374151;
        }

        .btn-secondary {
            background-color: #e5e7eb;
            color: #374151;
        }

        .btn-secondary:hover {
            background-color: #d1d5db;
        }

        .hero {
            padding: 5rem 1.5rem 2rem;
            text-align: center;
        }

        .hero h2 {
            font-size: 3rem;
            font-weight: 300;
            margin-bottom: 1rem;
            color: #1f2937;
        }

        .hero p {
            font-size: 1.25rem;
            color: #4b5563;
            max-width: 32rem;
            margin: 0 auto;
            line-height: 1.625;
        }

        /* Category filter styles */
        .category-filter {
            padding: 2rem 1.5rem;
        }

        .category-list {
            display: flex;
            flex-wrap: wrap;
            justify-content: center;
            gap: 0.75rem;
            margin-bottom: 3rem;
        }

        .category-btn {
            padding: 0.5rem 1.5rem;
            border-radius: 9999px;
            font-size: 0.875rem;
            transition: all 0.2s;
            cursor: pointer;
            border: 1px solid transparent;
            background-color: #f3f4f6;
            color: #4b5563;
        }

        .category-btn:hover {
            background-color: #e5e7eb;
        }

        /* Estado visual de categoría seleccionada */
        .category-btn.active {
            background-color: #111827;
            color: #ffffff;
            box-shadow: 0 2px 6px rgba(15, 23, 42, 0.35);
        }

        /* Search bar */
        .search-bar {
            padding: 0 1.5rem 2rem;
            display: flex;
            justify-content: center;
        }

        .search-inner {
            width: 100%;
            max-width: 480px;
        }

        #productSearch {
            width: 100%;
            padding: 0.6rem 0.9rem;
            border-radius: 9999px;
            border: 1px solid #d1d5db;
            font-size: 0.9rem;
            outline: none;
            transition: box-shadow 0.15s, border-color 0.15s;
        }

        #productSearch:focus {
            border-color: #111827;
            box-shadow: 0 0 0 1px #11182733;
        }

        /* Products grid */
        .productos-container {
            max-width: 1200px;
            margin: 0 auto 3rem;
            padding: 0 1.5rem;
        }

        .productos-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
            gap: 2rem;
        }

        .producto {
            overflow: hidden;
        }

        .producto-image-container {
            width: 200px;
            height: 200px;
            margin: 0 auto 1rem;
            background-color: #f9fafb;
            overflow: hidden;
        }

        .producto-imagen {
            width: 100%;
            height: 100%;
            object-fit: cover;
            transition: transform 0.3s;
        }

        .producto:hover .producto-imagen {
            transform: scale(1.05);
        }

        .producto-nombre {
            font-weight: 500;
            color: #1f2937;
            margin-bottom: 0.5rem;
        }

        .producto-descripcion {
            color: #6b7280;
            font-size: 0.875rem;
            margin-bottom: 0.5rem;
        }

        .producto-info {
            display: flex;
            justify-content: space-between;
            align-items: center;
        }

        .producto-precio {
            font-size: 1.125rem;
            font-weight: 300;
            color: #4b5563;
        }

        .btn-agregar-carrito {
            background-color: #1f2937;
            color: white;
            border: none;
            padding: 0.5rem 1rem;
            border-radius: 9999px;
            font-size: 0.875rem;
            cursor: pointer;
            transition: background-color 0.3s;
        }

        .btn-agregar-carrito:hover {
            background-color: #374151;
        }

        .footer {
            border-top: 1px solid #f3f4f6;
            padding: 3rem 0 1.5rem;
            margin-top: 3rem;
        }

        .footer-content {
            max-width: 1200px;
            margin: 0 auto;
            padding: 0 1.5rem;
            text-align: center;
        }

        .footer h3 {
            font-size: 1.5rem;
            font-weight: 300;
            margin-bottom: 1rem;
        }

        .footer p {
            color: #6b7280;
            margin-bottom: 2rem;
        }

        .copyright {
            color: #9ca3af;
            font-size: 0.875rem;
        }

        /* Cart page specific styles */
        .cart-section {
            padding: 2rem 1.5rem;
            max-width: 1200px;
            margin: 0 auto;
        }

        .cart-container {
            background-color: white;
            border-radius: 0.5rem;
            padding: 2rem;
            box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
        }

        .cart-section h2 {
            margin-bottom: 1.5rem;
            font-size: 1.5rem;
            color: #1f2937;
        }

        .cart-items {
            margin-bottom: 2rem;
        }

        .cart-item {
            display: flex;
            align-items: center;
            padding: 1.5rem 0;
            border-bottom: 1px solid #e5e7eb;
        }

        .cart-item:last-child {
            border-bottom: none;
        }

        .cart-item-image {
            width: 100px;
            height: 100px;
            margin-right: 1.5rem;
            flex-shrink: 0;
        }

        .cart-item-image img {
            width: 100%;
            height: 100%;
            object-fit: cover;
            border-radius: 0.375rem;
        }

        .cart-item-details {
            flex-grow: 1;
        }

        .cart-item-details h3 {
            margin-bottom: 0.5rem;
            font-size: 1.125rem;
            color: #1f2937;
        }

        .cart-item-quantity {
            display: flex;
            flex-direction: column;
            align-items: flex-end;
            gap: 0.5rem;
            min-width: 120px;
            align-self: flex-start;
        }

        .quantity-input {
            width: 60px;
            padding: 0.25rem;
            border: 1px solid #d1d5db;
            border-radius: 0.25rem;
            text-align: center;
        }

        .remove-item-btn {
            padding: 0.25rem 0.5rem;
            border: none;
            border-radius: 0.25rem;
            background-color: #dc2626;
            color: white;
            cursor: pointer;
            font-size: 0.75rem;
        }

        .remove-item-btn:hover {
            background-color: #b91c1c;
        }

        .cart-summary {
            border-top: 1px solid #e5e7eb;
            padding-top: 1.5rem;
        }

        .summary-row {
            display: flex;
            justify-content: space-between;
            margin-bottom: 0.75rem;
        }

        .summary-row.total-row {
            padding-top: 0.75rem;
            margin-top: 0.75rem;
            border-top: 1px solid #d1d5db;
            font-size: 1.125rem;
        }

        .summary-amount {
            font-weight: 500;
            color: #1f2937;
        }

        .cart-actions {
            display: flex;
            justify-content: space-between;
            margin-top: 1.5rem;
            gap: 1rem;
        }

        .cart-actions .btn-primary,
        .cart-actions .btn-secondary {
            flex: 1;
            padding: 0.75rem;
            text-align: center;
            border-radius: 0.375rem;
            cursor: pointer;
            font-size: 1rem;
            transition: background-color 0.15s;
            text-decoration: none;
            display: inline-block;
        }

        @media (max-width: 768px) {
            .cart-item {
                flex-direction: column;
                align-items: flex-start;
            }

            .cart-item-image {
                margin-right: 0;
                margin-bottom: 1rem;
                width: 120px;
                height: 120px;
            }

            .cart-item-quantity {
                width: 100%;
                align-items: flex-start;
                margin-top: 1rem;
                align-self: stretch;
            }

            .cart-actions {
                flex-direction: column;
            }

            .hero h2 {
                font-size: 2rem;
            }

            .productos-grid {
                grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
            }
        }
`
