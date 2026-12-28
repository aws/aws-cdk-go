package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const collectionSAMPTProperty: sam.CfnFunctionPropsMixin.CollectionSAMPTProperty = {
//     collectionId: 'collectionId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-collectionsampt.html
//
type CfnFunctionPropsMixin_CollectionSAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-collectionsampt.html#cfn-serverless-function-collectionsampt-collectionid
	//
	CollectionId *string `field:"optional" json:"collectionId" yaml:"collectionId"`
}

