# Adding a frontend feature

Walkthrough for an `orders` feature, in the shape of `src/features/notes`.
Assumes the contract already has the endpoints (approved with the plan) and
`make generate` has run, so `paths["/orders"]` exists in `src/api/schema.gen.ts`.

## 1. Types

Export the schema types you need from `src/shared/api/client.ts`:

```ts
export type Order = components["schemas"]["Order"];
export type NewOrder = components["schemas"]["NewOrder"];
```

## 2. `features/orders/queries.ts`

The only file in the feature that calls the client.

```ts
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, toError, type NewOrder } from "@/shared/api";

const ordersKey = ["orders"] as const;

export function useOrders() {
  return useQuery({
    queryKey: ordersKey,
    queryFn: async () => {
      const { data, error, response } = await api.GET("/orders");
      if (!data) throw toError(error, response);
      return data;
    },
  });
}

export function useCreateOrder() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (order: NewOrder) => {
      const { data, error, response } = await api.POST("/orders", { body: order });
      if (!data) throw toError(error, response);
      return data;
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ordersKey }),
  });
}
```

Paths, parameters and bodies are type-checked against the contract: a typo in
`"/orders"` or a missing required field is a compile error.

## 3. `features/orders/schema.ts`

```ts
export const orderFormSchema = z.object({
  total: z.number().int().positive("Total must be more than 0"),
});
```

Match the contract's limits (`minimum`, `maxLength`, `required`).

## 4. Components and route

Write `OrdersPage.tsx` like `NotesPage.tsx`: read state from the hooks, render
pending, error, empty and data states. Export it from `features/orders/index.ts`
and add a route in `src/router.tsx`:

```tsx
const ordersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/orders",
  component: OrdersPage,
});
// and add it to rootRoute.addChildren([...])
```

## 5. Tests

- `OrderForm.test.tsx`: validation errors with no request sent; a successful
  submit (assert method, path and body of the stubbed `fetch` call); the
  server's error message shown. Copy `NoteForm.test.tsx`.
- A Cypress spec in `cypress/e2e/` when the feature adds a user flow across
  the API.

Then `make lint && make test` (and `make e2e` for new flows).
