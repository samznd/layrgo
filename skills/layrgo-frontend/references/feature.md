# Adding a frontend feature

Walkthrough for an `orders` feature, in the shape of `src/features/notes`.
Assumes the contract already has the endpoints from the approved plan, and
`make generate` has run, so `paths["/orders"]` exists in `schema.gen.ts`.

Paths start at the app's folder: `frontend/` in a project with one app, or
`apps/<name>/` with several. When several apps need the feature, do steps 2 to 5
in each.

## 1. Types

Export the schema types you need from `src/lib/api-client.ts`:

```ts
export type Order = components["schemas"]["Order"];
export type NewOrder = components["schemas"]["NewOrder"];
```

With several apps, those two lines go in `packages/api-client/src/client.ts`, and
each app that uses them adds the names to the last line of its
`src/lib/api-client.ts`:

```ts
export { ApiRequestError, toError, type NewOrder, type Order } from "@repo/api-client";
```

## 2. One file per call, in `features/orders/api/`

`get-orders.ts` declares the fetcher, the query and the hook:

```ts
import { queryOptions, useSuspenseQuery } from "@tanstack/react-query";
import { api, toError, type Order } from "@/lib/api-client";

export const ordersKey = ["orders"] as const;

export async function getOrders(): Promise<Order[]> {
  const { data, error, response } = await api.GET("/orders");
  if (!data) throw toError(error, response);
  return data;
}

export function ordersQuery() {
  return queryOptions({ queryKey: ordersKey, queryFn: getOrders });
}

export function useOrders() {
  return useSuspenseQuery(ordersQuery());
}
```

`create-order.ts` declares the input schema, the fetcher and the mutation:

```ts
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";
import { api, toError, type NewOrder, type Order } from "@/lib/api-client";
import { ordersKey } from "./get-orders";

export const createOrderInput = z.object({
  total: z.number().int().positive("Total must be more than 0"),
});

export async function createOrder(order: NewOrder): Promise<Order> {
  const { data, error, response } = await api.POST("/orders", { body: order });
  if (!data) throw toError(error, response);
  return data;
}

export function useCreateOrder() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: createOrder,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ordersKey }),
  });
}
```

Paths, parameters and bodies are type-checked against the contract: a typo in
`"/orders"` or a missing required field is a compile error. Match the
contract's limits (`minimum`, `maxLength`, `required`) in the Zod schema.

A mutation without a form, such as a button on each row, has no input schema: the
fetcher takes the id, and the rest is the same.

## 3. Components, in `features/orders/components/`

Write `orders-list.tsx` and `order-form.tsx` like the notes ones: read data
with the hook, and render the empty and data states; loading is the nearest
`<Suspense>` boundary's job, and errors go to the page's error boundary. With
Next.js, start each with `"use client"`.

In a dashboard, build them from the shadcn/ui components, as its notes ones are:
a `Table` for the list, and `Field`, `Input` and `Button` for the form. In a
website, use Tailwind CSS alone.

A button that acts on one row is a component of its own, so each row has its own
mutation. Disable it while `isPending`, show `error.message` next to it, and put
the row's name in its `aria-label` ("Cancel order 12"), so a screen reader can
tell the buttons apart.

## 4. The page, in `app/`

**React + Vite:** add a page in `src/app/routes/orders.tsx` that wraps the list
in `<Suspense>`, and a route in `src/app/router.tsx` whose loader starts the
query:

```tsx
const ordersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/orders",
  loader: ({ context }) => context.queryClient.ensureQueryData(ordersQuery()),
  component: OrdersRoute,
});
// and add it to rootRoute.addChildren([...])
```

**Next.js:** add `src/app/orders/page.tsx`, a Server Component that loads the
data on the server inside `<Suspense>` and hands it to the client:

```tsx
export default function OrdersPage() {
  return (
    <main>
      <h1>Orders</h1>
      <Suspense fallback={<p>Loading…</p>}>
        <OrdersData />
      </Suspense>
    </main>
  );
}

async function OrdersData() {
  const queryClient = makeQueryClient();
  await queryClient.fetchQuery(ordersQuery());
  return (
    <HydrationBoundary state={dehydrate(queryClient)}>
      <OrdersList />
    </HydrationBoundary>
  );
}
```

## 5. Tests

- Add the endpoints to `src/testing/mocks/handlers.ts`, answering as the
  contract does.
- `order-form.test.tsx`: validation errors with nothing saved; a successful
  submit (check what the stand-in now holds); the server's error message,
  with a `server.use(...)` handler that fails. Copy `note-form.test.tsx`.
- With Vite, a page test through the router, like
  `src/app/routes/notes.test.tsx`.
- A Cypress spec in `cypress/e2e/` when the feature adds a user flow across
  the API.

Then `make lint && make test` (and `make e2e` for new flows).
