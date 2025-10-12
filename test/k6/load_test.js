import http from 'k6/http';
import { check } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 1000 },
    { duration: '30s', target: 1000 },
    { duration: '5s', target: 0 },
  ]
}

export default function() {
	const url = 'http://localhost:5000/orders';
  const payload = JSON.stringify({
    productID: 1,
    totalPrice: 25000,
    status: 'PENDING',
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(url, payload, params);

  check(res, {
    'status is 201': (r) => r.status === 201,
  });
}