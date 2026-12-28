package awswisdom


// Information about the message template attachment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const messageTemplateAttachmentProperty: wisdom.CfnMessageTemplatePropsMixin.MessageTemplateAttachmentProperty = {
//     attachmentId: 'attachmentId',
//     attachmentName: 'attachmentName',
//     s3PresignedUrl: 's3PresignedUrl',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-messagetemplateattachment.html
//
type CfnMessageTemplatePropsMixin_MessageTemplateAttachmentProperty struct {
	// The identifier of the attachment file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-messagetemplateattachment.html#cfn-wisdom-messagetemplate-messagetemplateattachment-attachmentid
	//
	AttachmentId *string `field:"optional" json:"attachmentId" yaml:"attachmentId"`
	// The name of the attachment file being uploaded.
	//
	// The name should include the file extension.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-messagetemplateattachment.html#cfn-wisdom-messagetemplate-messagetemplateattachment-attachmentname
	//
	AttachmentName *string `field:"optional" json:"attachmentName" yaml:"attachmentName"`
	// The S3 Presigned URL for the attachment file.
	//
	// When generating the PreSignedUrl, please ensure that the expires-in time is set to 30 minutes. The URL can be generated through the AWS Console or through the AWS CLI. For more information, see [Sharing objects with presigned URLs](https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-messagetemplate-messagetemplateattachment.html#cfn-wisdom-messagetemplate-messagetemplateattachment-s3presignedurl
	//
	S3PresignedUrl *string `field:"optional" json:"s3PresignedUrl" yaml:"s3PresignedUrl"`
}

