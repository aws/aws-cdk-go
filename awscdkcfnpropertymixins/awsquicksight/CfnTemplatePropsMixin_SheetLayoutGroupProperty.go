package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetLayoutGroupProperty: quicksight.CfnTemplatePropsMixin.SheetLayoutGroupProperty = {
//     id: 'id',
//     members: [{
//       id: 'id',
//       type: 'type',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-sheetlayoutgroup.html
//
type CfnTemplatePropsMixin_SheetLayoutGroupProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-sheetlayoutgroup.html#cfn-quicksight-template-sheetlayoutgroup-id
	//
	Id *string `field:"optional" json:"id" yaml:"id"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-sheetlayoutgroup.html#cfn-quicksight-template-sheetlayoutgroup-members
	//
	Members interface{} `field:"optional" json:"members" yaml:"members"`
}

