package awss3objectlambda


// A configuration used when creating an Object Lambda Access Point transformation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3objectlambda as s3objectlambda } from '@aws-cdk/cfn-property-mixins';
//
//   declare const contentTransformation: any;
//   const transformationConfigurationProperty: s3objectlambda.CfnAccessPointPropsMixin.TransformationConfigurationProperty = {
//     actions: ['actions'],
//     contentTransformation: contentTransformation,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3objectlambda-accesspoint-transformationconfiguration.html
//
type CfnAccessPointPropsMixin_TransformationConfigurationProperty struct {
	// A container for the action of an Object Lambda Access Point configuration.
	//
	// Valid inputs are `GetObject` , `HeadObject` , `ListObject` , and `ListObjectV2` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3objectlambda-accesspoint-transformationconfiguration.html#cfn-s3objectlambda-accesspoint-transformationconfiguration-actions
	//
	Actions *[]*string `field:"optional" json:"actions" yaml:"actions"`
	// A container for the content transformation of an Object Lambda Access Point configuration.
	//
	// Can include the FunctionArn and FunctionPayload. For more information, see [AwsLambdaTransformation](https://docs.aws.amazon.com/AmazonS3/latest/API/API_control_AwsLambdaTransformation.html) in the *Amazon S3 API Reference* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3objectlambda-accesspoint-transformationconfiguration.html#cfn-s3objectlambda-accesspoint-transformationconfiguration-contenttransformation
	//
	ContentTransformation interface{} `field:"optional" json:"contentTransformation" yaml:"contentTransformation"`
}

