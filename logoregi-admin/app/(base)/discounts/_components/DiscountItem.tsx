'use client';
import { Box } from '@chakra-ui/react';
import { create } from '@bufbuild/protobuf';
import { DeleteDiscountRequestSchema } from 'proto/scripts/pos/pos_service_pb';
import { useState } from 'react';
import { FaRegTrashAlt } from 'react-icons/fa';

import { useMutationDeleteDiscount } from '@/query/deleteDiscount';
import { Discount } from '@/types/Discount';
import { DeleteConfirmDialog } from '@/ui/dialog/DeleteConfirmDialog';
import { TCollectionItem } from '@/ui/table/TCollectionItem';
import { Td } from '@/ui/table/Td';
import { Tr } from '@/ui/table/Tr';

export function DiscountItem({ discount }: { discount: Discount }) {
  const [isOpenDelete, setIsOpenDelete] = useState(false);

  const deleteMutation = useMutationDeleteDiscount();
  const onCloseDelete = () => setIsOpenDelete(false);
  const onDelete = () => {
    setIsOpenDelete(false);
    deleteMutation.mutate(create(DeleteDiscountRequestSchema, { discountId: discount.id }), {
      onError: (error) => {
        window.alert(`割引の削除に失敗しました: ${error.message}`);
      },
    });
  };

  return (
    <TCollectionItem>
      <Tr>
        <Td>{discount.id}</Td>
        <Td>{discount.name}</Td>
        <Td>{Number(discount.discountPrice)}</Td>
        <Td>
          <Box
            as="button"
            color="red.500"
            aria-label={`${discount.name}を削除`}
            onClick={() => {
              if (!deleteMutation.isPending) setIsOpenDelete(true);
            }}
          >
            <FaRegTrashAlt />
          </Box>
        </Td>
      </Tr>
      <DeleteConfirmDialog
        targetName={discount.name}
        isOpen={isOpenDelete}
        onDelete={onDelete}
        onClose={onCloseDelete}
      />
    </TCollectionItem>
  );
}
