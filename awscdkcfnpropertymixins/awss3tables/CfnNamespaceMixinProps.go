package awss3tables


// Properties for CfnNamespacePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const cfnNamespaceMixinProps: s3tables.CfnNamespaceMixinProps = {
//     namespace: 'namespace',
//     tableBucketArn: 'tableBucketArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-namespace.html
//
type CfnNamespaceMixinProps struct {
	// The name of the namespace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-namespace.html#cfn-s3tables-namespace-namespace
	//
	Namespace *string `field:"optional" json:"namespace" yaml:"namespace"`
	// The Amazon Resource Name (ARN) of the table bucket to create the namespace in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-namespace.html#cfn-s3tables-namespace-tablebucketarn
	//
	TableBucketArn *string `field:"optional" json:"tableBucketArn" yaml:"tableBucketArn"`
}

