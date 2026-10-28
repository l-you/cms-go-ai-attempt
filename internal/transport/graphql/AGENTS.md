# GraphQL transport

Schema-first gqlgen owns wire contracts. Generated executable/model output is isolated in
generated/ and model/; never edit it manually. Handwritten resolvers map inputs, call application
use cases and map outputs; no authorization, SQL, publication policy or provider effects here.

Enable only required transports. Production request/body/AST/complexity/deadline budgets and
redacted errors must be verified before exposing the runnable API. This early read transport
is not a production server until the subsequent P02 budget/lifecycle gates pass.
