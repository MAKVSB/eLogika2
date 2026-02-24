import { initializeApp } from 'firebase/app';

const firebaseConfig = {
	apiKey: 'AIzaSyAW3uWbbOHIxrDExAbLzjaaS9SzeYFadqc',
	authDomain: 'elogika2.firebaseapp.com',
	projectId: 'elogika2',
	storageBucket: 'elogika2.firebasestorage.app',
	messagingSenderId: '788175504804',
	appId: '1:788175504804:web:7b0ea284a5aa9696df2d31'
};

const app = initializeApp(firebaseConfig);
export default app;
