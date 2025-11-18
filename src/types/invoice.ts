interface Invoice {
  id: string;
  accountID: string;
  amount: number;
  status: string;
  description: string;
  paymentType: string;
  cardLastDigits: string;
  created_at: string;
  updated_at: string;
}

export { type Invoice };