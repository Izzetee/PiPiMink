--
-- PostgreSQL database dump
--


-- Dumped from database version 16.13
-- Dumped by pg_dump version 16.13

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: audit_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_log (
    id text NOT NULL,
    "timestamp" timestamp with time zone DEFAULT now() NOT NULL,
    actor text NOT NULL,
    action text NOT NULL,
    target text NOT NULL,
    details text DEFAULT ''::text NOT NULL,
    reason text
);


--
-- Name: auth_providers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.auth_providers (
    id text NOT NULL,
    type text NOT NULL,
    name text NOT NULL,
    status text DEFAULT 'not_configured'::text NOT NULL,
    issuer_url text DEFAULT ''::text NOT NULL,
    client_id text DEFAULT ''::text NOT NULL,
    client_secret text DEFAULT ''::text NOT NULL,
    scopes text DEFAULT ''::text NOT NULL,
    redirect_uri text DEFAULT ''::text NOT NULL,
    auto_provision boolean DEFAULT false NOT NULL,
    server_url text DEFAULT ''::text NOT NULL,
    bind_dn text DEFAULT ''::text NOT NULL,
    base_dn text DEFAULT ''::text NOT NULL,
    search_filter text DEFAULT ''::text NOT NULL,
    group_mapping text DEFAULT ''::text NOT NULL,
    last_verified timestamp with time zone,
    created_at timestamp with time zone
);


--
-- Name: benchmark_results; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.benchmark_results (
    id integer NOT NULL,
    model_name text NOT NULL,
    source text NOT NULL,
    category text NOT NULL,
    task_id text NOT NULL,
    score double precision NOT NULL,
    latency_ms bigint DEFAULT 0 NOT NULL,
    run_at timestamp with time zone DEFAULT now() NOT NULL,
    judge_model text DEFAULT ''::text NOT NULL,
    response text DEFAULT ''::text NOT NULL
);


--
-- Name: benchmark_results_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.benchmark_results_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: benchmark_results_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.benchmark_results_id_seq OWNED BY public.benchmark_results.id;


--
-- Name: benchmark_task_configs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.benchmark_task_configs (
    task_id text NOT NULL,
    category text NOT NULL,
    prompt text NOT NULL,
    scoring_method text NOT NULL,
    expected_answer text,
    judge_criteria jsonb,
    enabled boolean DEFAULT true NOT NULL,
    is_builtin boolean DEFAULT true NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    judge_strictness integer DEFAULT 3 NOT NULL
);


--
-- Name: groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.groups (
    id text NOT NULL,
    name text NOT NULL,
    source text NOT NULL,
    member_count integer DEFAULT 0 NOT NULL,
    role text DEFAULT 'user'::text NOT NULL,
    synced_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: models; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.models (
    id integer NOT NULL,
    name text NOT NULL,
    source text NOT NULL,
    tags jsonb DEFAULT '{}'::jsonb,
    enabled boolean DEFAULT true,
    updated_at timestamp with time zone DEFAULT now(),
    has_reasoning boolean DEFAULT false
);


--
-- Name: models_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.models_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: models_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.models_id_seq OWNED BY public.models.id;


--
-- Name: routing_decisions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.routing_decisions (
    id integer NOT NULL,
    "timestamp" timestamp with time zone DEFAULT now() NOT NULL,
    prompt_snippet text NOT NULL,
    full_prompt text NOT NULL,
    analyzed_tags jsonb DEFAULT '[]'::jsonb NOT NULL,
    tag_relevance jsonb DEFAULT '{}'::jsonb NOT NULL,
    selected_model text NOT NULL,
    provider text DEFAULT ''::text NOT NULL,
    routing_reason text DEFAULT ''::text NOT NULL,
    evaluator_model text DEFAULT ''::text NOT NULL,
    evaluation_time_ms bigint DEFAULT 0 NOT NULL,
    cache_hit boolean DEFAULT false NOT NULL,
    latency_ms bigint DEFAULT 0 NOT NULL,
    status text DEFAULT 'success'::text NOT NULL,
    user_id text DEFAULT 'anonymous'::text NOT NULL
);


--
-- Name: routing_decisions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.routing_decisions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: routing_decisions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.routing_decisions_id_seq OWNED BY public.routing_decisions.id;


--
-- Name: routing_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.routing_rules (
    id text NOT NULL,
    group_id text NOT NULL,
    type text NOT NULL,
    providers jsonb,
    models jsonb,
    description text DEFAULT ''::text NOT NULL
);


--
-- Name: system_prompts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_prompts (
    key text NOT NULL,
    value text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_api_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_api_tokens (
    id text NOT NULL,
    user_id text NOT NULL,
    name text DEFAULT ''::text NOT NULL,
    token_hash text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_used_at timestamp with time zone,
    expires_at timestamp with time zone,
    revoked boolean DEFAULT false NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id text NOT NULL,
    name text NOT NULL,
    email text NOT NULL,
    role text DEFAULT 'user'::text NOT NULL,
    auth_source text DEFAULT 'local'::text NOT NULL,
    auth_provider_name text,
    groups_list jsonb DEFAULT '[]'::jsonb NOT NULL,
    last_login timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    request_count bigint DEFAULT 0 NOT NULL,
    token_usage bigint DEFAULT 0 NOT NULL,
    avatar_url text
);


--
-- Name: benchmark_results id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.benchmark_results ALTER COLUMN id SET DEFAULT nextval('public.benchmark_results_id_seq'::regclass);


--
-- Name: models id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.models ALTER COLUMN id SET DEFAULT nextval('public.models_id_seq'::regclass);


--
-- Name: routing_decisions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.routing_decisions ALTER COLUMN id SET DEFAULT nextval('public.routing_decisions_id_seq'::regclass);


--
-- Name: audit_log audit_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_log
    ADD CONSTRAINT audit_log_pkey PRIMARY KEY (id);


--
-- Name: auth_providers auth_providers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_providers
    ADD CONSTRAINT auth_providers_pkey PRIMARY KEY (id);


--
-- Name: benchmark_results benchmark_results_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.benchmark_results
    ADD CONSTRAINT benchmark_results_pkey PRIMARY KEY (id);


--
-- Name: benchmark_task_configs benchmark_task_configs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.benchmark_task_configs
    ADD CONSTRAINT benchmark_task_configs_pkey PRIMARY KEY (task_id);


--
-- Name: groups groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_pkey PRIMARY KEY (id);


--
-- Name: models models_name_source_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.models
    ADD CONSTRAINT models_name_source_key UNIQUE (name, source);


--
-- Name: models models_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.models
    ADD CONSTRAINT models_pkey PRIMARY KEY (id);


--
-- Name: routing_decisions routing_decisions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.routing_decisions
    ADD CONSTRAINT routing_decisions_pkey PRIMARY KEY (id);


--
-- Name: routing_rules routing_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.routing_rules
    ADD CONSTRAINT routing_rules_pkey PRIMARY KEY (id);


--
-- Name: system_prompts system_prompts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_prompts
    ADD CONSTRAINT system_prompts_pkey PRIMARY KEY (key);


--
-- Name: user_api_tokens user_api_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_api_tokens
    ADD CONSTRAINT user_api_tokens_pkey PRIMARY KEY (id);


--
-- Name: user_api_tokens user_api_tokens_token_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_api_tokens
    ADD CONSTRAINT user_api_tokens_token_hash_key UNIQUE (token_hash);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_audit_log_action; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_log_action ON public.audit_log USING btree (action);


--
-- Name: idx_audit_log_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_log_ts ON public.audit_log USING btree ("timestamp");


--
-- Name: idx_benchmark_results_category; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_benchmark_results_category ON public.benchmark_results USING btree (model_name, source, category);


--
-- Name: idx_benchmark_results_model; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_benchmark_results_model ON public.benchmark_results USING btree (model_name, source);


--
-- Name: idx_routing_decisions_model; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_routing_decisions_model ON public.routing_decisions USING btree (selected_model);


--
-- Name: idx_routing_decisions_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_routing_decisions_ts ON public.routing_decisions USING btree ("timestamp");


--
-- Name: idx_routing_decisions_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_routing_decisions_user ON public.routing_decisions USING btree (user_id);


--
-- Name: idx_user_api_tokens_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_api_tokens_hash ON public.user_api_tokens USING btree (token_hash);


--
-- Name: idx_user_api_tokens_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_api_tokens_user ON public.user_api_tokens USING btree (user_id);


--
-- Name: routing_rules routing_rules_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.routing_rules
    ADD CONSTRAINT routing_rules_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--


