-- Preserve the applied acceptance migration; strengthen new owner receipts through a forward change.
CREATE FUNCTION public.valid_provision_atom(mail_atom text) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT SET search_path = pg_catalog AS $$
    SELECT mail_atom <> '' AND left(mail_atom, 1) <> '.' AND right(mail_atom, 1) <> '.'
        AND strpos(mail_atom, '..') = 0
        AND mail_atom !~ '[[:space:][:cntrl:]]'
        AND translate(mail_atom, $special$()<>[]:;@\,"$special$, '') = mail_atom;
$$;

CREATE FUNCTION public.valid_provision_mailbox(mailbox text) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE STRICT SET search_path = pg_catalog AS $$
DECLARE
    local_part text;
    domain_part text;
    literal text;
    ipv4_suffix text;
    parsed inet;
    suffix inet;
BEGIN
    IF octet_length(mailbox) NOT BETWEEN 3 AND 254 OR mailbox <> lower(btrim(mailbox))
        OR mailbox !~ '^[^@[:space:][:cntrl:]]+@[^@[:space:][:cntrl:]]+$' THEN
        RETURN false;
    END IF;
    local_part := split_part(mailbox, '@', 1);
    domain_part := split_part(mailbox, '@', 2);
    IF NOT public.valid_provision_atom(local_part) THEN
        RETURN false;
    END IF;
    IF left(domain_part, 1) <> '[' THEN
        RETURN public.valid_provision_atom(domain_part);
    END IF;
    IF right(domain_part, 1) <> ']' THEN
        RETURN false;
    END IF;
    literal := substring(domain_part FROM 2 FOR char_length(domain_part) - 2);
    IF literal !~ '^[0-9a-f:.]+$' THEN
        RETURN false;
    END IF;
    parsed := literal::inet;
    IF family(parsed) = 4 THEN
        -- Go rejects abbreviated IPv4 and leading-zero octets.
        RETURN host(parsed) = literal;
    END IF;
    IF strpos(literal, '.') > 0 THEN
        ipv4_suffix := reverse(split_part(reverse(literal), ':', 1));
        suffix := ipv4_suffix::inet;
        IF family(suffix) <> 4 OR host(suffix) <> ipv4_suffix THEN
            RETURN false;
        END IF;
    END IF;
    -- Normalization lowercases the Go case-sensitive IPv6: prefix; unprefixed literals
    -- therefore require the IPv4-mapped range accepted by net.ParseIP(...).To4().
    RETURN parsed <<= '::ffff:0:0/96'::inet;
EXCEPTION WHEN invalid_text_representation OR numeric_value_out_of_range THEN
    RETURN false;
END;
$$;

COMMENT ON FUNCTION public.valid_provision_mailbox(text) IS
    'Canonical plain-mailbox guard for provision receipts, matching pinned Go dot atoms/IP literals within stored job bounds.';

CREATE OR REPLACE FUNCTION public.check_provision_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    job_record public.jobs%ROWTYPE;
    audit_record public.audit_events%ROWTYPE;
    expected_hash bytea;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
        WHERE actor_id = NEW.actor_id AND operation_code = NEW.operation_code AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete command acceptance';
    END IF;
    SELECT * INTO job_record FROM public.jobs WHERE id = command_record.result_job_id;
    IF NOT FOUND OR job_record.job_kind <> 9
        OR job_record.created_by IS DISTINCT FROM command_record.actor_id
        OR job_record.payload->>'commandId' IS DISTINCT FROM job_record.id::text
        OR NOT coalesce(public.valid_provision_mailbox(job_record.payload->>'email'), false) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted job';
    END IF;
    expected_hash := sha256(
        convert_to('cms.identity.provision/v1', 'UTF8') || decode('00', 'hex')
        || decode(CASE job_record.payload->>'role' WHEN '1' THEN '01' WHEN '2' THEN '02' END, 'hex')
        || convert_to(job_record.payload->>'email', 'UTF8')
    );
    IF command_record.request_hash IS DISTINCT FROM expected_hash THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted request';
    END IF;
    SELECT * INTO audit_record FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND action_code = 1 AND target_type = 1
            AND target_id = job_record.id;
    IF NOT FOUND OR audit_record.metadata->'role' IS DISTINCT FROM job_record.payload->'role'
        OR audit_record.created_at < command_record.created_at
        OR audit_record.created_at > command_record.completed_at THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched acceptance audit';
    END IF;
    RETURN NULL;
END;
$$;
