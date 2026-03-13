-- SOAL 1
select *
from t_policy, t_client
where t_policy.client_number = t_client.client_number
and t_policy.policy_submit_date > '2018-01-15'
and extract(month from t_client.birth_date) = 9;

-- SOAL 2
select *
from t_policy, t_agent
where t_policy.agent_code = t_agent.agent_code
and t_policy.policy_status = 'INFORCE'
and t_agent.agent_office = 'JAKARTA';


-- SOAL 3
update t_agent
set basic_commission = (
    select (commission / premium) * 100
    from t_policy
    where t_policy.agent_code = t_agent.agent_code
    limit 1
);

-- SOAL 4
update t_policy
set policy_due_date = date_trunc('month', policy_submit_date + interval '30 days') 
                      + interval '1 month' 
                      - interval '1 day';


-- SOAL 5 
select *
from t_policy, t_agent
where t_policy.agent_code = t_agent.agent_code
and (t_policy.premium * (1 - t_policy.discount / 100.0)) < 1000000
order by t_policy.premium asc;