package awss3vectors


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   textSearchConfigurationProperty := &TextSearchConfigurationProperty{
//   	Language: jsii.String("language"),
//   	MetadataKey: jsii.String("metadataKey"),
//   }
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

