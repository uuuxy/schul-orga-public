import js from '@eslint/js';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import ts from 'typescript-eslint';
import svelteParser from 'svelte-eslint-parser';
import sonarjs from 'eslint-plugin-sonarjs';

export default [
	js.configs.recommended,
	...ts.configs.recommended,
	...svelte.configs['flat/recommended'],
	{
		languageOptions: {
			globals: {
				...globals.browser,
				...globals.node
			}
		}
	},
	{
		files: ['**/*.svelte'],
		languageOptions: {
			parserOptions: {
				parser: ts.parser
			}
		}
	},
	// Handle .svelte.ts files (Svelte 5 runes syntax like $state, $derived)
	{
		files: ['**/*.svelte.ts'],
		languageOptions: {
			parser: svelteParser,
			parserOptions: {
				parser: ts.parser
			}
		}
	},
	{
		files: ['static/sw.js'],
		languageOptions: {
			globals: {
				...globals.serviceworker
			}
		}
	},
	// Disable overly strict navigation rule for static route strings
	{
		files: ['**/*.svelte', '**/*.ts'],
		rules: {
			'svelte/no-navigation-without-resolve': 'off'
		}
	},
	// $bindable() in $props() destructuring is a Svelte 5 runes pattern;
	// ESLint can't see that the value flows through Svelte's compiler.
	{
		files: ['**/*.svelte'],
		rules: {
			'no-useless-assignment': 'off'
		}
	},
	// Hausregel (docs/ERLEDIGT.md, Schritt 2b): Komplexität je Funktion höchstens 15 –
	// dieselbe Schwelle wie SonarQube S3776 und die Go-Ratsche im Backend. Nur diese eine
	// Regel aus sonarjs, nicht das ganze Paket. Ausnahmen gibt es keine.
	{
		files: ['**/*.ts', '**/*.svelte'],
		plugins: { sonarjs },
		rules: {
			'sonarjs/cognitive-complexity': ['error', 15]
		}
	},
	{
		ignores: ['build/', '.svelte-kit/', 'dist/', 'coverage/']
	}
];
