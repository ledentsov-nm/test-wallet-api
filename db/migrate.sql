CREATE TABLE IF NOT EXISTS public.wallets (
    id uuid PRIMARY KEY,
    amount numeric NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS public.payments (
    id uuid PRIMARY KEY,
    wallet uuid NOT NULL,
    amount numeric NOT NULL,
    status text NOT NULL,
    before_amount numeric NOT NULL,
    after_amount numeric NOT NULL,
    created_at timestamp with time zone NOT NULL
);

CREATE OR REPLACE PROCEDURE public.pay_proc(
    p_wallet_id uuid,
    p_amount numeric,
    p_amount_valid boolean,
    INOUT p_payment jsonb
)
LANGUAGE plpgsql
AS $$
DECLARE
    max_balance constant numeric := 1.7976931348623157e308;
    v_before_balance numeric;
    v_after_balance numeric;
    v_status text;
BEGIN
    SELECT amount INTO v_before_balance
    FROM public.wallets
    WHERE id = p_wallet_id
    FOR UPDATE;

    IF NOT FOUND THEN
        p_payment := NULL;
        RETURN;
    END IF;

    v_after_balance := v_before_balance + p_amount;
    IF p_amount_valid AND v_after_balance BETWEEN 0 AND max_balance THEN
        v_status := 'DONE';
        UPDATE public.wallets
        SET amount = v_after_balance, updated_at = now()
        WHERE id = p_wallet_id;
    ELSE
        v_status := 'REJECTED';
        v_after_balance := v_before_balance;
    END IF;

    INSERT INTO public.payments (id, wallet, amount, status, before_amount, after_amount, created_at)
    VALUES (gen_random_uuid(), p_wallet_id, p_amount, v_status, v_before_balance, v_after_balance, now())
    RETURNING jsonb_build_object(
        'id', id,
        'walletId', wallet,
        'amount', amount,
        'status', status,
        'beforeAmount', before_amount,
        'afterAmount', after_amount,
        'createdAt', created_at
    ) INTO p_payment;
END;
$$;
