'use client';

import {toDiscountFromProto} from '@/types/Discount';
import { Table } from '@/ui/table/Table';
import { TableHeader } from '@/ui/table/TableHader';
import { Tbody } from '@/ui/table/Tbody';
import { Th } from '@/ui/table/Th';

import { AddButton } from './_components/AddButton';
import { DiscountItem } from './_components/DiscountItem';
import {useQueryDiscounts} from "@/query/getDiscounts";

export default function Discounts() {
  const { data } = useQueryDiscounts();
  const discounts = data?.discounts?.map((discount) => {
    return toDiscountFromProto(discount);
  }) ?? [];

  return (
    <>
      <Table>
        <TableHeader>
          <Th>ID</Th>
          <Th>名前</Th>
          <Th>割引価格</Th>
          <Th>操作</Th>
        </TableHeader>
        <Tbody>
          {discounts.map((discount) => (
            <DiscountItem key={discount.id} discount={discount} />
          ))}
        </Tbody>
      </Table>
      <AddButton />
    </>
  );
}
