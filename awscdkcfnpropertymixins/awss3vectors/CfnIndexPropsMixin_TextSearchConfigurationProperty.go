package awss3vectors


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3vectors as s3vectors } from '@aws-cdk/cfn-property-mixins';
//   const textSearchConfigurationProperty: s3vectors.CfnIndexPropsMixin.TextSearchConfigurationProperty = {
//     language: 'language',
//     metadataKey: 'metadataKey',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-index-textsearchconfiguration.html
//
type CfnIndexPropsMixin_TextSearchConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-index-textsearchconfiguration.html#cfn-s3vectors-index-textsearchconfiguration-language
	//
	Language *string `field:"optional" json:"language" yaml:"language"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-index-textsearchconfiguration.html#cfn-s3vectors-index-textsearchconfiguration-metadatakey
	//
	MetadataKey *string `field:"optional" json:"metadataKey" yaml:"metadataKey"`
}

